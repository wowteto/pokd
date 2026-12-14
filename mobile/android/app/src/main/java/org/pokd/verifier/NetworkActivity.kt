package org.pokd.verifier

import android.app.Activity
import android.os.Bundle
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import org.json.JSONObject
import java.util.concurrent.Executors

/**
 * Block explorer + PER portfolio viewer backed by the PC gateway.
 *
 * Read-only: it never signs or submits transactions. Every result is fetched
 * from the configured gateway (default 10.0.2.2 for the Android emulator).
 */
class NetworkActivity : Activity() {

    private val executor = Executors.newSingleThreadExecutor()
    private lateinit var gatewayInput: EditText
    private lateinit var holderInput: EditText
    private lateinit var rightsIdInput: EditText
    private lateinit var heightInput: EditText
    private lateinit var output: TextView

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val content = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(32, 32, 32, 32)
        }
        gatewayInput = EditText(this).apply { setText("http://10.0.2.2:8080") }
        heightInput = EditText(this).apply { hint = "Block height (optional)" }
        holderInput = EditText(this).apply { hint = "Holder DID (PER portfolio)" }
        rightsIdInput = EditText(this).apply { hint = "Rights id (per:right:...)" }
        output = TextView(this).apply { text = "Ready" }
        val scroll = ScrollView(this).apply { addView(output) }

        fun button(label: String, action: () -> Unit) {
            content.addView(Button(this).apply { text = label; setOnClickListener { action() } })
        }

        content.addView(gatewayInput)
        button("Network status") { load("status", "/status") }
        button("Validators") { load("validators", "/validators") }
        content.addView(heightInput)
        button("Load block") {
            val h = heightInput.text.toString().trim()
            load("block", if (h.isEmpty()) "/block" else "/block?height=$h")
        }
        content.addView(holderInput)
        button("PER portfolio (by holder)") {
            val holder = holderInput.text.toString().trim()
            if (holder.isEmpty()) show("Enter a holder DID first") else load("rights", "/query/rights?holder=$holder")
        }
        content.addView(rightsIdInput)
        button("PER right detail") {
            val id = rightsIdInput.text.toString().trim()
            if (id.isEmpty()) show("Enter a rights id first") else load("right", "/query/right?rights_id=$id")
        }
        content.addView(scroll)
        setContentView(content)
    }

    private fun show(text: String) {
        runOnUiThread { output.text = text }
    }

    private fun load(label: String, path: String) {
        val base = gatewayInput.text.toString().trim().trimEnd('/')
        show("Loading $label…")
        executor.execute {
            try {
                val json = httpGetJson(base + path)
                show("$label:\n" + pretty(json).take(6000))
            } catch (e: Exception) {
                show("$label failed: ${e.message}")
            }
        }
    }

    private fun pretty(json: JSONObject): String = try {
        json.toString(2)
    } catch (e: Exception) {
        json.toString()
    }
}
