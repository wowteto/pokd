package org.pokd.verifier

import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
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
        val commitHeight: Long = 0L,
    )

    fun verifyBlock(block: JSONObject, validators: List<ValidatorInfo>, chainId: String): VerificationResult {
        val lastCommit = block.getJSONObject("last_commit")
        val commitHeight = lastCommit.optString("height").toLongOrNull() ?: 0L
        val commitRound = lastCommit.optString("round").toLongOrNull() ?: 0L
        val blockId = lastCommit.getJSONObject("block_id")
        val blockHash = hexToBytes(blockId.optString("hash"))
        // Real CometBFT RPC JSON names this "parts" (integer total); proto
        // fixtures use "part_set_header" (string total). Accept both —
        // missing it silently zeroes the part-set header and every
        // signature fails verification.
        val psh = blockId.optJSONObject("parts") ?: blockId.optJSONObject("part_set_header")
        val pshTotal = psh?.optString("total")?.toLongOrNull() ?: 0L
        val pshHash = hexToBytes(psh?.optString("hash") ?: "")

        val byAddress = validators.associateBy { it.address.uppercase() }
        val totalPower = validators.sumOf { it.votingPower }

        var verifiedPower = 0L
        var checked = 0
        val sigs = lastCommit.optJSONArray("signatures") ?: return VerificationResult(false, 0, totalPower, blockHash.toHex(), 0, commitHeight)
        for (i in 0 until sigs.length()) {
            val sig = sigs.getJSONObject(i)
            // Real CometBFT RPC JSON encodes BlockIdFlag as integer 2, while
            // protojson fixtures use the string name; accept both (device
            // debugging showed string-only checks skip every signature).
            val flag = sig.optString("block_id_flag")
            if (flag != "BLOCK_ID_FLAG_COMMIT" && flag != "2") continue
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
        return VerificationResult(valid, verifiedPower, totalPower, blockHash.toHex(), checked, commitHeight)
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
        // Pure Ed25519: JCA "Ed25519" providers are unavailable on some
        // Android images (see Ed25519Pure). Behaviour is identical everywhere.
        return Ed25519Pure.verify(pubkeyRaw, message, signature)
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

fun httpGetJson(url: String, readTimeoutMs: Int = 30_000, authToken: String = ""): JSONObject {
    val conn = (URL(url).openConnection() as HttpURLConnection).apply {
        requestMethod = "GET"
        connectTimeout = 10_000
        // Gateway task creation can block a GET for ~1-2 min (on-chain tx
        // retries); callers that poll tasks pass a longer budget.
        readTimeout = readTimeoutMs
        if (authToken.isNotBlank()) {
            setRequestProperty("X-POKD-Token", authToken)
        }
    }
    val code = conn.responseCode
    val stream = if (code in 200..299) conn.inputStream else conn.errorStream
    val text = stream?.bufferedReader()?.use { it.readText() } ?: "{}"
    val json = JSONObject(text)
    if (code !in 200..299) {
        throw IllegalStateException("HTTP $code: ${json.optString("error", text)}")
    }
    return json
}

fun httpPostJson(url: String, body: JSONObject, authToken: String = ""): JSONObject {
    val conn = (URL(url).openConnection() as HttpURLConnection).apply {
        requestMethod = "POST"
        doOutput = true
        setRequestProperty("Content-Type", "application/json")
        if (authToken.isNotBlank()) {
            setRequestProperty("X-POKD-Token", authToken)
        }
        connectTimeout = 10_000
        // Gateway tx relay retries on-chain submission (worst case ~2 min);
        // the read budget must exceed that or registration/attestation POSTs
        // spuriously time out while the gateway is still working.
        readTimeout = 180_000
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
