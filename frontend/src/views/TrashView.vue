<template>
  <div class="trash-view">
    <div class="trash-header">
      <h2>{{ $t("sidebar.recycleBin") || "Recycle Bin" }}</h2>
      <p>{{ $t("sidebar.recycleBinDesc") || "Files deleted from the root are moved here. Deleting from here removes them permanently." }}</p>
    </div>
    <div class="trash-list">
      <div v-if="items.length === 0" class="empty-state">
        <i class="material-symbols">delete_sweep</i>
        <p>{{ $t("sidebar.trashEmpty") || "Your recycle bin is empty" }}</p>
      </div>
      <div v-else class="trash-grid">
        <div v-for="item in items" :key="item.path" class="trash-item" @contextmenu.prevent="openContextMenu($event, item)">
          <div class="item-info">
            <i class="material-symbols" :class="getItemIcon(item)">file_present</i>
            <span class="item-name">{{ item.name }}</span>
          </div>
          <div class="item-actions">
            <button @click="restoreItem(item)" class="action-button restore" title="Restore">
              <i class="material-symbols">restore_from_trash</i>
            </button>
            <button @click="deleteItem(item)" class="action-button delete" title="Delete Permanently">
              <i class="material-symbols">delete_forever</i>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { state, mutations } from "@/store";
import { trashApi } from "@/api/trash";
import { notify } from "@/notify";

export default {
  name: "TrashView",
  data() {
    return {
      items: [],
      loading: false,
    };
  },
  computed: {
    currentSource() {
      // Try the active file request source first, then the last-used source,
      // then fall back to the first available source so /trash always works.
      return (
        state.req?.source ||
        state.sources.current ||
        Object.keys(state.sources.info || {})[0] ||
        null
      );
    },
  },
  async created() {
    await this.loadTrash();
  },
  methods: {
    async loadTrash() {
      const source = this.currentSource;

      if (!source) {
        console.error("No source found for trash view");
        return;
      }
      this.loading = true;
      try {
        const result = await trashApi.getItems(source);
        // The API returns null when the trash is empty; normalise to []
        this.items = Array.isArray(result) ? result : [];
      } catch (err) {
        notify.error("Failed to load recycle bin");
      } finally {
        this.loading = false;
      }
    },
    async restoreItem(item) {
      try {
        await trashApi.restoreItem(this.currentSource, item.path);
        notify.success(`${item.name} restored successfully`);
        await this.loadTrash();
      } catch (err) {
        notify.error("Failed to restore item");
      }
    },
    async deleteItem(item) {
      if (!confirm("Are you sure you want to permanently delete this item?")) return;
      try {
        await trashApi.deleteItem(this.currentSource, item.path);
        notify.success(`${item.name} deleted permanently`);
        await this.loadTrash();
      } catch (err) {
        notify.error("Failed to delete item");
      }
    },
    getItemIcon(item) {
      // Simplified icon logic: in a real app, we'd check extensions
      return "material-symbols";
    },
    openContextMenu(event, item) {
      mutations.showPrompt({
        name: "ContextMenu",
        props: {
          item: item,
          isTrash: true,
        },
      });
    },
  },
};
</script>

<style scoped>
.trash-view {
  padding: 2em;
  color: var(--textPrimary);
}
.trash-header {
  margin-bottom: 2em;
  text-align: center;
}
.trash-header h2 {
  margin: 0;
  font-size: 2em;
}
.trash-header p {
  color: var(--textSecondary);
}
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  margin-top: 5em;
  color: var(--textSecondary);
  gap: 1em;
}
.empty-state i {
  font-size: 5em;
  opacity: 0.5;
}
.trash-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 1em;
}
.trash-item {
  background: var(--surfaceSecondary);
  padding: 1em;
  border-radius: 0.5em;
  display: flex;
  justify-content: space-between;
  align-items: center;
  transition: background 0.2s;
  cursor: pointer;
}
.trash-item:hover {
  background: var(--alt-background);
}
.item-info {
  display: flex;
  align-items: center;
  gap: 0.75em;
  overflow: hidden;
}
.item-name {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.item-actions {
  display: flex;
  gap: 0.5em;
}
.action-button {
  background: none;
  border: none;
  color: var(--textSecondary);
  cursor: pointer;
  padding: 0.25em;
  border-radius: 0.25em;
  transition: color 0.2s, background 0.2s;
}
.action-button:hover {
  background: var(--background);
  color: var(--primaryColor);
}
.action-button.delete:hover {
  color: #ff4d4d;
}
</style>
