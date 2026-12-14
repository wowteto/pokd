package org.pokd.verifier

import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
import java.security.KeyFactory
import java.security.Signature
import java.security.spec.X509EncodedKeySpec
import java.time.Instant
import java.util.Base64

/**
 * Verifies a block's last_commit precommit signatures on-device:
 * rebuilds each CanonicalVote sign-bytes, verifies the Ed25519 signature,
 * and sums voting power. Result is valid iff verified COMMIT signatures
 * reach at least 2/3 of total voting power.
 */
object BlockVerifier {

    data class VerificationResult(
        val valid: Boolean,
        val verifiedPower: Long,
        val totalPower: Long,
        val blockHashHex: String,
        val votesChecked: Int,
    )

    fun verifyBlock(block: JSONObject, validators: List<ValidatorInfo>, chainId: String): VerificationResult {
        val lastCommit = block.getJSONObject("last_commit")
        val commitHeight = lastCommit.optString("height").toLongOrNull() ?: 0L
        val commitRound = lastCommit.optString("round").toLongOrNull() ?: 0L
        val blockId = lastCommit.getJSONObject("block_id")
        val blockHash = hexToBytes(blockId.optString("hash"))
        val psh = blockId.optJSONObject("part_set_header")
        val pshTotal = psh?.optString("total")?.toLongOrNull() ?: 0L
        val pshHash = hexToBytes(psh?.optString("hash") ?: "")

        val byAddress = validators.associateBy { it.address.uppercase() }
        val totalPower = validators.sumOf { it.votingPower }

        var verifiedPower = 0L
        var checked = 0
        val sigs = lastCommit.optJSONArray("signatures") ?: return VerificationResult(false, 0, totalPower, blockHash.toHex(), 0)
        for (i in 0 until sigs.length()) {
            val sig = sigs.getJSONObject(i)
            if (sig.optString("block_id_flag") != "BLOCK_ID_FLAG_COMMIT") continue
            val address = sig.optString("validator_address").uppercase()
            val validator = byAddress[address] ?: continue
            val ts = parseInstant(sig.optString("timestamp"))
            val signBytes = VoteSignBytes.build(
                chainId = chainId,
                height = commitHeight,
                round = commitRound,
                blockHash = blockHash,
                partSetTotal = pshTotal,
                partSetHash = pshHash,
                timestampSeconds = ts.epochSecond,
                timestampNanos = ts.nano,
            )
            val signature = Base64.getDecoder().decode(sig.optString("signature"))
            checked++
            if (verifyEd25519(validator.pubkeyRaw, signBytes, signature)) {
                verifiedPower += validator.votingPower
            }
        }
        val valid = totalPower > 0 && verifiedPower * 3 >= totalPower * 2
        return VerificationResult(valid, verifiedPower, totalPower, blockHash.toHex(), checked)
    }

    data class ValidatorInfo(val address: String, val pubkeyRaw: ByteArray, val votingPower: Long)

    fun parseValidators(validatorsJson: JSONObject): List<ValidatorInfo> {
        val arr = validatorsJson.optJSONArray("validators") ?: return emptyList()
        val out = mutableListOf<ValidatorInfo>()
        for (i in 0 until arr.length()) {
            val v = arr.getJSONObject(i)
            val pub = v.optJSONObject("pub_key") ?: continue
            val raw = Base64.getDecoder().decode(pub.optString("value"))
            out.add(
                ValidatorInfo(
                    address = v.optString("address").uppercase(),
                    pubkeyRaw = raw,
                    votingPower = v.optString("voting_power").toLongOrNull() ?: 0L,
                )
            )
        }
        return out
    }

    private fun verifyEd25519(pubkeyRaw: ByteArray, message: ByteArray, signature: ByteArray): Boolean {
        return try {
            val spkiPrefix = byteArrayOf(
                0x30, 0x2A, 0x30, 0x05, 0x06, 0x03, 0x2B, 0x65, 0x70, 0x03, 0x21, 0x00
            )
            val pub = KeyFactory.getInstance("Ed25519")
                .generatePublic(X509EncodedKeySpec(spkiPrefix + pubkeyRaw))
            val s = Signature.getInstance("Ed25519")
            s.initVerify(pub)
            s.update(message)
            s.verify(signature)
        } catch (e: Exception) {
            false
        }
    }

    private fun parseInstant(text: String): Instant {
        return try {
            Instant.parse(text)
        } catch (e: Exception) {
            Instant.EPOCH
        }
    }

    fun hexToBytes(hex: String): ByteArray {
        if (hex.isEmpty()) return ByteArray(0)
        return hex.chunked(2).map { it.toInt(16).toByte() }.toByteArray()
    }

    fun ByteArray.toHex(): String = joinToString("") { "%02x".format(it) }
}

fun httpGetJson(url: String): JSONObject {
    val conn = (URL(url).openConnection() as HttpURLConnection).apply {
        requestMethod = "GET"
        connectTimeout = 10_000
        readTimeout = 10_000
    }
    val text = conn.inputStream.bufferedReader().use { it.readText() }
    return JSONObject(text)
}

fun httpPostJson(url: String, body: JSONObject): JSONObject {
    val conn = (URL(url).openConnection() as HttpURLConnection).apply {
        requestMethod = "POST"
        doOutput = true
        setRequestProperty("Content-Type", "application/json")
        connectTimeout = 10_000
        readTimeout = 15_000
    }
    conn.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
    val code = conn.responseCode
    val stream = if (code in 200..299) conn.inputStream else conn.errorStream
    val text = stream?.bufferedReader()?.use { it.readText() } ?: "{}"
    val json = JSONObject(text)
    if (code !in 200..299) {
        throw IllegalStateException("HTTP $code: ${json.optString("error", text)}")
    }
    return json
}
