package app.livedock.android

import android.content.ClipData
import android.content.Intent
import android.os.Bundle
import android.view.DragEvent
import android.view.LayoutInflater
import android.view.View
import android.widget.Button
import android.widget.CheckBox
import android.widget.ImageButton
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity

class CustomizeGridActivity : AppCompatActivity() {
    companion object {
        const val EXTRA_IDS = "camera_ids"
        const val EXTRA_NAMES = "camera_names"
        const val EXTRA_SELECTED = "selected_ids"
    }

    private data class Item(
        val id: String,
        val name: String,
        var selected: Boolean,
        val catalogIndex: Int
    )

    private lateinit var container: LinearLayout
    private val items = mutableListOf<Item>()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_customize_grid)
        container = findViewById(R.id.customize_list)
        findViewById<ImageButton>(R.id.customize_back).setOnClickListener { finish() }
        findViewById<Button>(R.id.customize_cancel).setOnClickListener { finish() }
        findViewById<Button>(R.id.customize_save).setOnClickListener { save() }
        findViewById<Button>(R.id.customize_reset).setOnClickListener {
            items.sortBy { it.catalogIndex }
            render()
        }

        val ids = intent.getStringArrayExtra(EXTRA_IDS).orEmpty()
        val names = intent.getStringArrayExtra(EXTRA_NAMES).orEmpty()
        val selected = intent.getStringArrayExtra(EXTRA_SELECTED).orEmpty().toList()
        val selectedSet = selected.toSet()
        for ((index, id) in ids.withIndex()) {
            items.add(Item(id, names.getOrNull(index) ?: id, id in selectedSet, index))
        }
        // Selected cameras keep their saved order; the rest follow the catalog.
        items.sortWith(compareBy<Item> { if (it.selected) 0 else 1 }.thenBy { if (it.selected) selected.indexOf(it.id) else it.catalogIndex })
        render()
    }

    private fun render() {
        container.removeAllViews()
        val inflater = LayoutInflater.from(this)
        for ((position, item) in items.withIndex()) {
            val row = inflater.inflate(R.layout.item_customize_camera, container, false)
            row.findViewById<TextView>(R.id.customize_position).text = (position + 1).toString()
            row.tag = item.id
            row.setBackgroundResource(if (item.selected) R.drawable.bg_camera_row_selected else R.drawable.bg_camera_row)
            row.findViewById<TextView>(R.id.customize_name).text = item.name
            val check = row.findViewById<CheckBox>(R.id.customize_selected)
            check.isChecked = item.selected
            check.setOnCheckedChangeListener { _, checked ->
                if (checked && items.count { it.selected } >= MAX_SELECTED_CAMERAS) {
                    check.isChecked = false
                    Toast.makeText(this, R.string.camera_selection_limit, Toast.LENGTH_SHORT).show()
                    return@setOnCheckedChangeListener
                }
                item.selected = checked
                row.setBackgroundResource(if (checked) R.drawable.bg_camera_row_selected else R.drawable.bg_camera_row)
            }
            val up = row.findViewById<View>(R.id.customize_up)
            val down = row.findViewById<View>(R.id.customize_down)
            val canUp = items.indexOf(item) > 0
            val canDown = items.indexOf(item) < items.size - 1
            up.isEnabled = canUp
            down.isEnabled = canDown
            up.alpha = if (canUp) 1f else 0.3f
            down.alpha = if (canDown) 1f else 0.3f
            up.setOnClickListener { move(item, -1) }
            down.setOnClickListener { move(item, 1) }
            row.findViewById<View>(R.id.customize_handle).setOnLongClickListener {
                it.startDragAndDrop(
                    ClipData.newPlainText("camera", item.id),
                    View.DragShadowBuilder(row),
                    item.id,
                    0
                )
                true
            }
            row.setOnDragListener { _, event ->
                when (event.action) {
                    DragEvent.ACTION_DRAG_STARTED -> true
                    DragEvent.ACTION_DROP -> {
                        val source = event.localState as? String
                        if (source != null && source != item.id) {
                            dropBefore(source, item.id)
                        }
                        true
                    }
                    else -> true
                }
            }
            container.addView(row)
        }
    }

    private fun move(item: Item, delta: Int) {
        val from = items.indexOf(item)
        val to = from + delta
        if (from < 0 || to < 0 || to >= items.size) return
        items.removeAt(from)
        items.add(to, item)
        render()
    }

    private fun dropBefore(sourceId: String, targetId: String) {
        val from = items.indexOfFirst { it.id == sourceId }
        if (from < 0) return
        val item = items.removeAt(from)
        val to = items.indexOfFirst { it.id == targetId }
        items.add(if (to < 0) items.size else to, item)
        render()
    }

    private fun save() {
        val selected = items.filter { it.selected }.map { it.id }
        setResult(RESULT_OK, Intent().putExtra(EXTRA_SELECTED, selected.toTypedArray()))
        finish()
    }
}
