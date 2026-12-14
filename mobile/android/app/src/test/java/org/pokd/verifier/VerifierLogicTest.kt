package org.pokd.verifier

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class CanonicalBytesTest {

    private fun hexToBytes(hex: String): ByteArray {
        if (hex.isEmpty()) return ByteArray(0)
        return hex.chunked(2).map { it.toInt(16).toByte() }.toByteArray()
    }

    private fun ByteArray.toHex(): String = joinToString("") { "%02x".format(it) }

    @Test
    fun attestationVectorMatches() {
        val signed = CanonicalBytes.attestationBytes(
            chainId = "pokd-localnet-1",
            taskId = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
            inputHash = ByteArray(32) { 0xAB.toByte() },
            verifierPubkey = ByteArray(32) { 0xCD.toByte() },
            result = "valid",
            resultHash = ByteArray(32) { 0x11.toByte() },
            height = 42,
            nonce = 7,
        )
        assertEquals(
            "706f6b642f6d6f762f6174746573746174696f6e2f76310000000f706f6b642d6c6f63616c6e65742d31000000403031323334353637383961626364656630313233343536373839616263646566303132333435363738396162636465663031323334353637383961626364656600000020abababababababababababababababababababababababababababababababab00000020cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd0000000576616c6964000000201111111111111111111111111111111111111111111111111111111111111111000000000000002a0000000000000007",
            signed.toHex()
        )
    }

    @Test
    fun registrationVectorMatches() {
        val signed = CanonicalBytes.registrationBytes(
            did = "did:pokd:verifier1",
            pubkey = ByteArray(32) { 0xCD.toByte() },
            ownerAddress = "pokd1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqv7j0u2",
        )
        // Recompute expected from the shared JSON semantics: prefix + fields.
        assertEquals("pokd/mov/register/v1", String(signed.copyOfRange(0, 20), Charsets.UTF_8))
        assertFalse(signed.isEmpty())
        // Round-trip field structure: second field length 32 pubkey follows did field.
        assertEquals(20 + 4 + "did:pokd:verifier1".length + 4 + 32 + 4 + "pokd1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqv7j0u2".length, signed.size)
    }
}

class BlockVerifierTest {

    private fun loadFixture(): JSONObject {
        val text = javaClass.getResourceAsStream("/block_fixture.json")!!.bufferedReader().readText()
        return JSONObject(text)
    }

    @Test
    fun voteSignBytesMatchGoVector() {
        val fixture = loadFixture()
        val built = VoteSignBytes.build(
            chainId = "pokd-localnet-1",
            height = 7,
            round = 0,
            blockHash = ByteArray(32) { 0xAA.toByte() },
            partSetTotal = 3,
            partSetHash = ByteArray(32) { 0xBB.toByte() },
            timestampSeconds = 1700000000,
            timestampNanos = 123456789,
        )
        assertEquals(fixture.getString("sign_bytes_hex"), built.joinToString("") { "%02x".format(it) })
    }

    @Test
    fun verifyBlockAcceptsValidCommit() {
        val fixture = loadFixture()
        val validators = BlockVerifier.parseValidators(fixture.getJSONObject("validators"))
        val result = BlockVerifier.verifyBlock(
            fixture.getJSONObject("block"),
            validators,
            fixture.getString("chain_id"),
        )
        assertTrue(result.valid)
        assertEquals(2L, result.verifiedPower)
        assertEquals(2L, result.totalPower)
        assertEquals(1, result.votesChecked)
    }

    @Test
    fun verifyBlockRejectsTamperedSignature() {
        val fixture = loadFixture()
        val tampered = JSONObject(fixture.toString())
        val sigs = tampered.getJSONObject("block").getJSONObject("last_commit").getJSONArray("signatures")
        val first = sigs.getJSONObject(0)
        val sigBytes = java.util.Base64.getDecoder().decode(first.getString("signature"))
        sigBytes[0] = (sigBytes[0].toInt() xor 0xFF).toByte()
        first.put("signature", java.util.Base64.getEncoder().encodeToString(sigBytes))

        val validators = BlockVerifier.parseValidators(tampered.getJSONObject("validators"))
        val result = BlockVerifier.verifyBlock(
            tampered.getJSONObject("block"),
            validators,
            tampered.getString("chain_id"),
        )
        assertFalse(result.valid)
        assertEquals(0L, result.verifiedPower)
    }
}
