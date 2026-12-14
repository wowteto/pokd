package org.pokd.verifier

import java.io.ByteArrayOutputStream
import java.nio.ByteBuffer
import java.nio.ByteOrder

/**
 * Builds CometBFT CanonicalVote sign-bytes (MarshalDelimited) exactly as the
 * Go implementation (types.VoteSignBytes, cometbft v0.40.x):
 *
 *   signBytes = uvarint(len) || proto(CanonicalVote)
 *
 * CanonicalVote:
 *   1: type (enum varint)          PRECOMMIT = 2
 *   2: height (sfixed64)
 *   3: round (sfixed64)
 *   4: block_id (CanonicalBlockID { 1: hash, 2: CanonicalPartSetHeader{1: total, 2: hash} })
 *   5: timestamp (Timestamp { 1: seconds varint, 2: nanos varint })
 *   6: chain_id (string)
 *
 * Proto3 zero values are omitted. Verified against
 * mobile/protocol/testdata/vote_signbytes_vector.json.
 */
object VoteSignBytes {

    fun build(
        chainId: String,
        height: Long,
        round: Long,
        blockHash: ByteArray,
        partSetTotal: Long,
        partSetHash: ByteArray,
        timestampSeconds: Long,
        timestampNanos: Int,
    ): ByteArray {
        val psh = ByteArrayOutputStream()
        if (partSetTotal != 0L) {
            psh.writeVarintField(1, partSetTotal)
        }
        if (partSetHash.isNotEmpty()) {
            psh.writeBytesField(2, partSetHash)
        }

        val blockId = ByteArrayOutputStream()
        if (blockHash.isNotEmpty()) {
            blockId.writeBytesField(1, blockHash)
        }
        blockId.writeBytesField(2, psh.toByteArray())

        val timestamp = ByteArrayOutputStream()
        if (timestampSeconds != 0L) {
            timestamp.writeVarintField(1, timestampSeconds)
        }
        if (timestampNanos != 0) {
            timestamp.writeVarintField(2, timestampNanos.toLong())
        }

        val vote = ByteArrayOutputStream()
        vote.writeVarintField(1, 2L) // PRECOMMIT
        if (height != 0L) {
            vote.writeSfixed64Field(2, height)
        }
        if (round != 0L) {
            vote.writeSfixed64Field(3, round)
        }
        vote.writeBytesField(4, blockId.toByteArray())
        vote.writeBytesField(5, timestamp.toByteArray())
        if (chainId.isNotEmpty()) {
            vote.writeBytesField(6, chainId.toByteArray(Charsets.UTF_8))
        }

        val body = vote.toByteArray()
        val out = ByteArrayOutputStream()
        out.writeUvarint(body.size.toLong())
        out.write(body)
        return out.toByteArray()
    }

    private fun ByteArrayOutputStream.writeUvarint(value: Long) {
        var v = value
        while (true) {
            if ((v and 0x7FL) == v) {
                write(v.toInt() and 0x7F)
                return
            }
            write((v.toInt() and 0x7F) or 0x80)
            v = v ushr 7
        }
    }

    private fun ByteArrayOutputStream.writeVarintField(field: Int, value: Long) {
        writeUvarint(((field shl 3) or 0).toLong())
        writeUvarint(value)
    }

    private fun ByteArrayOutputStream.writeSfixed64Field(field: Int, value: Long) {
        writeUvarint(((field shl 3) or 1).toLong())
        val buf = ByteBuffer.allocate(8).order(ByteOrder.LITTLE_ENDIAN).putLong(value).array()
        write(buf)
    }

    private fun ByteArrayOutputStream.writeBytesField(field: Int, data: ByteArray) {
        writeUvarint(((field shl 3) or 2).toLong())
        writeUvarint(data.size.toLong())
        write(data)
    }
}
