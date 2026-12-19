package org.pokd.verifier

import android.app.Activity
import android.os.Bundle
import android.view.ViewGroup
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView
import org.json.JSONObject
import java.util.concurrent.Executors

/**
 * POKD Mobile Verifier (devnet closed loop):
 *
 * 1. Load/create the device Ed25519 identity (keystore-wrapped).
 * 2. Register the verifier key via the PC gateway (Ed25519 proof of possession).
 * 3. Poll for an assigned verification task.
 * 4. Fetch the latest block + validator set through the gateway and verify
 *    precommit signatures ON DEVICE (BlockVerifier).
 * 5. Sign a canonical attestation and submit it through the gateway relayer.
 * 6. Poll PoMV records and display the outcome.
 *
 * Launch with intent extra "autopilot"="1" to run the full loop automatically.
 */
class MainActivity : Activity() {

    private val executor = Executors.newSingleThreadExecutor()
    private lateinit var identity: VerifierIdentity
    private lateinit var gatewayInput: EditText
    private lateinit var tokenInput: EditText
    private lateinit var statusView: TextView
    private lateinit var resultView: TextView

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        identity = VerifierIdentity(this)

        val layout = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(32, 32, 32, 32)
        }
        val title = TextView(this).apply {
            text = "POKD Mobile Verifier (devnet)"
            textSize = 20f
        }
        gatewayInput = EditText(this).apply {
            setText(intent?.getStringExtra("gateway")?.takeIf { it.isNotBlank() } ?: "http://10.0.2.2:8080")
            hint = "Gateway URL (emulator: 10.0.2.2:8080, device: PC LAN IP:8080)"
        }
        tokenInput = EditText(this).apply {
            setText(intent?.getStringExtra("token").orEmpty())
            hint = "Gateway X-POKD-Token (optional on loopback)"
        }
        statusView = TextView(this).apply { text = "Idle" }
        val runButton = Button(this).apply {
            text = "Run verification loop"
            setOnClickListener { runLoop() }
        }
        resultView = TextView(this).apply { text = "" }

        val networkButton = Button(this).apply {
            text = "Explorer & PER portfolio"
            setOnClickListener { startActivity(android.content.Intent(this@MainActivity, NetworkActivity::class.java)) }
        }
        layout.addView(title)
        layout.addView(networkButton)
        layout.addView(gatewayInput)
        layout.addView(tokenInput)
        layout.addView(statusView)
        layout.addView(runButton)
        layout.addView(resultView)
        setContentView(layout, LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))

        if (intent?.getStringExtra("autopilot") == "1") {
            runLoop()
        }
    }

    private fun setStatus(text: String) {
        runOnUiThread { statusView.text = text }
    }

    private fun setResult(text: String) {
        runOnUiThread { resultView.text = text }
    }

    private fun runLoop() {
        val gateway = gatewayInput.text.toString().trim().trimEnd('/')
        val token = tokenInput.text.toString().trim()
        val prefs = getSharedPreferences("pokd_verifier", MODE_PRIVATE)
        executor.execute {
            try {
                setStatus("step1: identity")
                val tmpId = identity.loadOrCreate("did:pokd:android-device")
                val pubkeyHex = tmpId.publicKeyRaw.toHex()
                val did = "did:pokd:android-" + pubkeyHex.take(16)
                val id = VerifierIdentity.Identity(tmpId.publicKeyRaw, did)

                setStatus("step2: gateway info")
                val info = retryConnect(20) { httpGetJson("$gateway/info", authToken = token) }
                val owner = info.getString("owner_address")
                val chainId = info.getString("chain_id")

                setStatus("step3: register verifier")
                val pop = identity.sign(CanonicalBytes.registrationBytes(did, id.publicKeyRaw, owner))
                val regBody = JSONObject()
                    .put("did", did)
                    .put("pubkey_hex", pubkeyHex)
                    .put("pop_signature_hex", pop.toHex())
                try {
                    retryConnect(3) { httpPostJson("$gateway/register", regBody, authToken = token) }
                } catch (e: Exception) {
                    if (!e.message.orEmpty().contains("already", ignoreCase = true) &&
                        !e.message.orEmpty().contains("duplicate", ignoreCase = true)
                    ) throw e
                    setStatus("step3: already registered")
                }

                setStatus("step4: fetch task")
                var task: JSONObject? = null
                for (attempt in 1..15) {
                    try {
                        task = httpGetJson("$gateway/tasks/next?pubkey_hex=$pubkeyHex", readTimeoutMs = 180_000, authToken = token)
                        break
                    } catch (e: Exception) {
                        setStatus("step4: waiting for task (${attempt})")
                        Thread.sleep(2_000)
                    }
                }
                if (task == null) {
                    setResult("FAIL: no task assigned (create one via gateway /tasks)")
                    return@execute
                }
                val taskId = task.getString("task_id")
                val inputHash = BlockVerifier.hexToBytes(task.getString("input_hash_hex"))
                val deadline = task.getLong("deadline_height")

                setStatus("step5: fetch block + validators")
                val statusJson = retryConnect(10) { httpGetJson("$gateway/status", authToken = token) }
                val sync = statusJson.getJSONObject("result").getJSONObject("sync_info")
                var latestHeight = sync.getString("latest_block_height").toLong()
                if (latestHeight < 2L) latestHeight = 2L
                val blockJson = retryConnect(10) { httpGetJson("$gateway/block?height=$latestHeight", authToken = token) }
                val blockResult = blockJson.getJSONObject("result")
                val validatorsJson = retryConnect(10) { httpGetJson("$gateway/validators?height=${latestHeight - 1}", authToken = token) }
                val validators = BlockVerifier.parseValidators(validatorsJson.getJSONObject("result"))

                setStatus("step6: verify commit signatures on device")
                val verification = BlockVerifier.verifyBlock(blockResult.getJSONObject("block"), validators, chainId)
                val result = if (verification.valid) "valid" else "invalid"
                val resultHash = BlockVerifier.hexToBytes(verification.blockHashHex)
                // last_commit seals commitHeight (latestHeight - 1), matching on-chain LastBlockId.Hash records.
                val sealedHeight = if (verification.commitHeight > 0L) verification.commitHeight else (latestHeight - 1L)
                val height = sealedHeight.coerceAtMost(deadline)
                val nonce = prefs.getLong("nonce_$pubkeyHex", 0L) + 1L
                prefs.edit().putLong("nonce_$pubkeyHex", nonce).apply()

                setStatus("step7: sign + submit attestation")
                val signed = CanonicalBytes.attestationBytes(
                    chainId = chainId,
                    taskId = taskId,
                    inputHash = inputHash,
                    verifierPubkey = id.publicKeyRaw,
                    result = result,
                    resultHash = resultHash,
                    height = height,
                    nonce = nonce,
                )
                val signature = identity.sign(signed)
                val attBody = JSONObject()
                    .put("task_id", taskId)
                    .put("verifier_pubkey_hex", pubkeyHex)
                    .put("result", result)
                    .put("result_hash_hex", verification.blockHashHex)
                    .put("height", height)
                    .put("nonce", nonce)
                    .put("signature_hex", signature.toHex())
                httpPostJson("$gateway/attestations", attBody, authToken = token)

                setStatus("step8: poll PoMV")
                var pomvCount = 0
                for (attempt in 1..10) {
                    try {
                        val pomv = httpGetJson("$gateway/pomv?task_id=$taskId", authToken = token)
                        val records = pomv.optJSONArray("records")
                        pomvCount = records?.length() ?: 0
                        if (pomvCount > 0) break
                    } catch (e: Exception) {
                        // keep polling
                    }
                    Thread.sleep(2_000)
                }

                val summary =
                    "did=$did\n" +
                        "task=$taskId\n" +
                        "verify: valid=${verification.valid} power=${verification.verifiedPower}/${verification.totalPower} votes=${verification.votesChecked}\n" +
                        "result=$result\n" +
                        "POMV_RECORDS=$pomvCount"
                setResult(summary)
                setStatus(if (pomvCount > 0) "DONE: contribution recorded" else "submitted; PoMV not yet visible")
            } catch (e: Exception) {
                setStatus("error")
                setResult("FAIL: ${e.message}")
            }
        }
    }

    /**
     * Retries a gateway call on transient failures. Emulator guest networking
     * (WiFi association/DHCP via slirp) can lag boot completion by tens of
     * seconds; real devices also flap. Connect/timeout errors at loop start
     * must not be fatal.
     */
    private fun <T> retryConnect(attempts: Int, block: () -> T): T {
        var last: Exception? = null
        for (i in 1..attempts) {
            try {
                return block()
            } catch (e: Exception) {
                last = e
                if (i < attempts) Thread.sleep(3_000)
            }
        }
        throw last!!
    }

    private fun ByteArray.toHex(): String = joinToString("") { "%02x".format(it) }
}
