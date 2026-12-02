package app.livedock.android.standalone

import android.content.Context
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteException
import android.database.sqlite.SQLiteOpenHelper

internal class StandaloneDatabase(context: Context, name: String) :
    SQLiteOpenHelper(context.applicationContext, name, null, 1, {
        // Preserve a damaged file for an explicit recovery decision.
        throw SQLiteException("Banco do catálogo corrompido")
    }) {

    override fun onConfigure(db: SQLiteDatabase) = db.setForeignKeyConstraintsEnabled(true)

    override fun onCreate(db: SQLiteDatabase) {
        db.execSQL(
            """
            CREATE TABLE cameras (
                id TEXT NOT NULL PRIMARY KEY,
                name TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 120),
                enabled INTEGER NOT NULL CHECK (enabled IN (0, 1)),
                display_order INTEGER NOT NULL CHECK (display_order BETWEEN 0 AND 2147483647),
                created_at INTEGER NOT NULL CHECK (created_at >= 0),
                updated_at INTEGER NOT NULL CHECK (updated_at >= created_at)
            )
            """.trimIndent()
        )
        db.execSQL(
            """
            CREATE TABLE sources (
                id TEXT NOT NULL PRIMARY KEY,
                camera_id TEXT NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
                role TEXT NOT NULL CHECK (role IN ('SINGLE', 'MAIN', 'SUB')),
                name TEXT CHECK (length(trim(name)) BETWEEN 1 AND 120),
                enabled INTEGER NOT NULL CHECK (enabled IN (0, 1)),
                display_order INTEGER NOT NULL CHECK (display_order BETWEEN 0 AND 2147483647),
                endpoint_record TEXT NOT NULL CHECK (length(endpoint_record) BETWEEN 3 AND 11000),
                credential_record TEXT CHECK (length(credential_record) BETWEEN 3 AND 256),
                UNIQUE (camera_id, id)
            )
            """.trimIndent()
        )
        db.execSQL(
            """
            CREATE TABLE panels (
                id TEXT NOT NULL PRIMARY KEY,
                name TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 120),
                layout_slots INTEGER NOT NULL CHECK (layout_slots IN (1, 2, 3, 4, 6, 9, 12))
            )
            """.trimIndent()
        )
        db.execSQL(
            """
            CREATE TABLE panel_items (
                panel_id TEXT NOT NULL REFERENCES panels(id) ON DELETE CASCADE,
                position INTEGER NOT NULL CHECK (position BETWEEN 0 AND 2147483647),
                camera_id TEXT NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
                preferred_source_id TEXT,
                PRIMARY KEY (panel_id, position),
                UNIQUE (panel_id, camera_id),
                FOREIGN KEY (camera_id, preferred_source_id) REFERENCES sources(camera_id, id)
            )
            """.trimIndent()
        )
        db.execSQL("CREATE INDEX panel_items_camera_source ON panel_items(camera_id, preferred_source_id)")
        db.execSQL(
            """
            CREATE TRIGGER clear_panel_source BEFORE DELETE ON sources
            BEGIN
                UPDATE panel_items SET preferred_source_id = NULL
                WHERE camera_id = OLD.camera_id AND preferred_source_id = OLD.id;
            END
            """.trimIndent()
        )
    }

    override fun onUpgrade(db: SQLiteDatabase, oldVersion: Int, newVersion: Int) {
        throw SQLiteException("Migração do catálogo indisponível")
    }
}
