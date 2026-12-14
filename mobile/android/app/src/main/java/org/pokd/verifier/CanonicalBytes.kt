package org.pokd.verifier

import java.io.ByteArrayOutputStream
import java.nio.ByteBuffer
import java.nio.ByteOrder

/**
 * Canonical signing bytes for the mobile verification protocol.
 *
 * MUST byte-match the Go reference implementation in
 * chain/x/verification/types/types.go and the vectors in
 * mobile/protocol/testdata/verification_vectors.json:
 *
 *   field(x) = uint32BE(len(x)) || x
 *   u64(n)   = 8-byte big-endian
 */
object CanonicalBytes {
    private fun ByteArrayOutputStream.field(data: ByteArray) {
        val len = ByteBuffer.allocate(4).order(ByteOrder.BIG_ENDIAN).putInt(data.size).array()
        write(len)
        write(data)
    }

    private fun ByteArrayOutputStream.u64(value: Long) {
        val buf = ByteBuffer.allocate(8).order(ByteOrder.BIG_ENDIAN).putLong(value).array()
        write(buf)
    }

    fun registrationBytes(did: String, pubkey: ByteArray, ownerAddress: String): ByteArray {
        val out = ByteArrayOutputStream()
        out.write("pokd/mov/register/v1".toByteArray(Charsets.UTF_8))
        out.field(did.toByteArray(Charsets.UTF_8))
        out.field(pubkey)
        out.field(ownerAddress.toByteArray(Charsets.UTF_8))
        return out.toByteArray()
    }

    fun attestationBytes(
        chainId: String,
        taskId: String,
        inputHash: ByteArray,
        verifierPubkey: ByteArray,
        result: String,
        resultHash: ByteArray,
        height: Long,
        nonce: Long,
    ): ByteArray {
        val out = ByteArrayOutputStream()
        out.write("pokd/mov/attestation/v1".toByteArray(Charsets.UTF_8))
        out.field(chainId.toByteArray(Charsets.UTF_8))
        out.field(taskId.toByteArray(Charsets.UTF_8))
        out.field(inputHash)
        out.field(verifierPubkey)
        out.field(result.toByteArray(Charsets.UTF_8))
        out.field(resultHash)
        out.u64(height)
        out.u64(nonce)
        return out.toByteArray()
    }
}
