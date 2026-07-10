import { fetchJSON, fetchURL } from "@/api/utils";
import { getApiPath } from "@/utils/url";

export const trashApi = {
  // GET /api/trash?source=...  → list trashed items
  async getItems(source) {
    const url = getApiPath("trash", { source });
    return fetchJSON(url);
  },

  // POST /api/trash/restore?source=...&path=...  → restore item
  async restoreItem(source, path) {
    const url = getApiPath("trash/restore", { source, path });
    await fetchURL(url, { method: "POST" });
  },

  // DELETE /api/trash?source=...&path=...  → permanently delete
  async deleteItem(source, path) {
    const url = getApiPath("trash", { source, path });
    await fetchURL(url, { method: "DELETE" });
  },
};
