package org.pokd.verifier

import java.math.BigInteger
import java.security.MessageDigest

/**
 * Pure-Kotlin Ed25519 (RFC 8032) over BigInteger arithmetic.
 *
 * Why: Android security providers do not consistently expose
 * KeyPairGenerator/Signature "Ed25519" (device testing on API 34 emulator
 * images showed "Ed25519 KeyPairGenerator not available"), while desktop JVMs
 * do — provider-dependent behaviour made on-device verification impossible.
 * This implementation is provider-independent and deterministic everywhere.
 *
 * Extended twisted-Edwards coordinates (Hisil et al.): point addition and
 * doubling need no field inversions (one inversion per encode), which keeps
 * sign/verify fast enough on-device. An earlier affine version needed two
 * inversions per addition and saturated the emulator CPU during consensus
 * verification (observed ANR); do not regress to affine scalar multiplication.
 */
object Ed25519Pure {

    private val q: BigInteger = BigInteger.ONE.shiftLeft(255).subtract(BigInteger.valueOf(19))
    private val l: BigInteger = BigInteger.ONE.shiftLeft(252)
        .add(BigInteger("27742317777372353535851937790883648493"))
    private val d: BigInteger =
        BigInteger.valueOf(-121665).multiply(BigInteger.valueOf(121666).modInverse(q)).mod(q)
    private val d2: BigInteger = d.multiply(BigInteger.TWO).mod(q)
    private val iSqrtMinus1: BigInteger =
        BigInteger.TWO.modPow(q.subtract(BigInteger.ONE).divide(BigInteger.valueOf(4)), q)

    /** Extended point (X, Y, Z, T): affine (X/Z, Y/Z), T = XY/Z. */
    private data class EPoint(val x: BigInteger, val y: BigInteger, val z: BigInteger, val t: BigInteger)

    private val identity = EPoint(BigInteger.ZERO, BigInteger.ONE, BigInteger.ONE, BigInteger.ZERO)
    private val by: BigInteger = BigInteger.valueOf(4).multiply(BigInteger.valueOf(5).modInverse(q)).mod(q)
    private val base: EPoint

    init {
        val bx = recoverX(by)
        base = EPoint(bx, by, BigInteger.ONE, bx.multiply(by).mod(q))
    }

    private fun inv(a: BigInteger): BigInteger = a.mod(q).modInverse(q)

    private fun recoverX(y: BigInteger): BigInteger {
        val xx = (y.multiply(y).subtract(BigInteger.ONE))
            .multiply(inv(d.multiply(y).multiply(y).add(BigInteger.ONE))).mod(q)
        var x = xx.modPow(q.add(BigInteger.valueOf(3)).shiftRight(3), q)
        if (x.multiply(x).subtract(xx).mod(q) != BigInteger.ZERO) {
            x = x.multiply(iSqrtMinus1).mod(q)
        }
        if (x.multiply(x).subtract(xx).mod(q) != BigInteger.ZERO) {
            throw IllegalArgumentException("point not on curve")
        }
        if (x.testBit(0)) {
            x = q.subtract(x)
        }
        return x
    }

    private fun addE(p: EPoint, r: EPoint): EPoint {
        val a = p.y.subtract(p.x).multiply(r.y.subtract(r.x)).mod(q)
        val b = p.y.add(p.x).multiply(r.y.add(r.x)).mod(q)
        val c = d2.multiply(p.t).multiply(r.t).mod(q)
        val dd = BigInteger.TWO.multiply(p.z).multiply(r.z).mod(q)
        val e = b.subtract(a)
        val f = dd.subtract(c)
        val g = dd.add(c)
        val h = b.add(a)
        return EPoint(e.multiply(f).mod(q), g.multiply(h).mod(q), f.multiply(g).mod(q), e.multiply(h).mod(q))
    }

    private fun doubleE(p: EPoint): EPoint {
        val a = p.x.multiply(p.x).mod(q)
        val b = p.y.multiply(p.y).mod(q)
        val c = BigInteger.TWO.multiply(p.z).multiply(p.z).mod(q)
        val dd = q.subtract(a) // -a (curve parameter a = -1)
        val e = p.x.add(p.y).multiply(p.x.add(p.y)).mod(q).subtract(a).subtract(b)
        val g = dd.add(b)
        val f = g.subtract(c)
        val h = dd.subtract(b)
        return EPoint(e.multiply(f).mod(q), g.multiply(h).mod(q), f.multiply(g).mod(q), e.multiply(h).mod(q))
    }

    private fun scalarMult(p: EPoint, e: BigInteger): EPoint {
        var result = identity
        var addend = p
        var i = 0
        while (i < e.bitLength()) {
            if (e.testBit(i)) {
                result = addE(result, addend)
            }
            addend = doubleE(addend)
            i++
        }
        return result
    }

    private fun equalE(p: EPoint, r: EPoint): Boolean =
        p.x.multiply(r.z).mod(q) == r.x.multiply(p.z).mod(q) &&
            p.y.multiply(r.z).mod(q) == r.y.multiply(p.z).mod(q)

    private fun leInt(b: ByteArray): BigInteger = BigInteger(1, b.reversedArray())

    private fun intToLe(x: BigInteger, len: Int = 32): ByteArray {
        val out = ByteArray(len)
        var v = x
        for (i in 0 until len) {
            out[i] = v.and(BigInteger.valueOf(0xFF)).toByte()
            v = v.shiftRight(8)
        }
        return out
    }

    private fun encodePoint(p: EPoint): ByteArray {
        val zInv = inv(p.z)
        val x = p.x.multiply(zInv).mod(q)
        val y = p.y.multiply(zInv).mod(q)
        val out = intToLe(y)
        if (x.testBit(0)) {
            out[31] = (out[31].toInt() or 0x80).toByte()
        }
        return out
    }

    private fun decodePoint(b: ByteArray): EPoint {
        require(b.size == 32) { "encoded point must be 32 bytes" }
        val sign = b[31].toInt() and 0x80 != 0
        val yBytes = b.copyOf()
        yBytes[31] = (yBytes[31].toInt() and 0x7F).toByte()
        val y = leInt(yBytes)
        if (y >= q) throw IllegalArgumentException("y out of range")
        var x = recoverX(y)
        if (x == BigInteger.ZERO && sign) throw IllegalArgumentException("negative zero x")
        if (x.testBit(0) != sign) {
            x = q.subtract(x)
        }
        return EPoint(x, y, BigInteger.ONE, x.multiply(y).mod(q))
    }

    private fun sha512(vararg parts: ByteArray): ByteArray {
        val md = MessageDigest.getInstance("SHA-512")
        for (part in parts) md.update(part)
        return md.digest()
    }

    private fun clamp(h: ByteArray): BigInteger {
        val a = h.copyOfRange(0, 32)
        a[0] = (a[0].toInt() and 0xF8).toByte()
        a[31] = (a[31].toInt() and 0x3F or 0x40).toByte()
        return leInt(a)
    }

    private fun hint(m: ByteArray): BigInteger = leInt(sha512(m))

    /** Derives the 32-byte public key from a 32-byte seed (RFC 8032). */
    fun publicKey(seed: ByteArray): ByteArray {
        require(seed.size == 32) { "seed must be 32 bytes" }
        val a = clamp(sha512(seed))
        return encodePoint(scalarMult(base, a))
    }

    /** Signs [message] with the 32-byte [seed]; returns 64-byte signature. */
    fun sign(seed: ByteArray, message: ByteArray): ByteArray {
        require(seed.size == 32) { "seed must be 32 bytes" }
        val h = sha512(seed)
        val a = clamp(h)
        val prefix = h.copyOfRange(32, 64)
        val pub = encodePoint(scalarMult(base, a))
        val r = hint(prefix + message).mod(l)
        val encodedR = encodePoint(scalarMult(base, r))
        val k = hint(encodedR + pub + message).mod(l)
        val s = r.add(k.multiply(a)).mod(l)
        return encodedR + intToLe(s)
    }

    /** Verifies [signature] on [message] under 32-byte raw [publicKey]. */
    fun verify(publicKey: ByteArray, message: ByteArray, signature: ByteArray): Boolean {
        return try {
            if (publicKey.size != 32 || signature.size != 64) return false
            val s = leInt(signature.copyOfRange(32, 64))
            if (s < BigInteger.ZERO || s >= l) return false
            val rPoint = decodePoint(signature.copyOfRange(0, 32))
            val aPoint = decodePoint(publicKey)
            val k = hint(signature.copyOfRange(0, 32) + publicKey + message)
            val left = scalarMult(base, s)
            val right = addE(rPoint, scalarMult(aPoint, k))
            equalE(left, right)
        } catch (e: Exception) {
            false
        }
    }
}
