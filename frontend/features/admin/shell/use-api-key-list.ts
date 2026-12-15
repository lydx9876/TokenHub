import { useEffect, useMemo, useState } from "react";
import { canAccessView } from "../core/navigation";
import { type AdminUser, type APIKey, type APIKeyListPage, type ApiContext, type ViewKey } from "../core/types";
import { tx } from "../i18n/runtime";
import { adminFetch, isAuthExpiredError, readLoadError } from "../resources/payloads";
import type { PaginationState } from "../shared/pagination";

type APIKeyListArgs = {
  api: ApiContext;
  activeView: ViewKey;
  adminToken: string;
  currentUser: AdminUser | null;
  query: string;
  dataKeys: APIKey[];
  onError: (message: string) => void;
};

/**
 * Loads the API key list from the server with status, keyword, and page
 * parameters. The bulk `data.keys` list keeps the rest of the console working;
 * this hook only takes over while the API keys view is active.
 */
export function useAPIKeyList({ api, activeView, adminToken, currentUser, query, dataKeys, onError }: APIKeyListArgs) {
  const [status, setStatus] = useState("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [pageData, setPageData] = useState<APIKeyListPage | null>(null);

  useEffect(() => {
    if (!adminToken || !currentUser || activeView !== "api-keys" || !canAccessView(currentUser, activeView)) {
      setPageData(null);
      return;
    }
    const controller = new AbortController();
    const timer = setTimeout(() => {
      void (async () => {
        try {
          const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) });
          if (status !== "all") params.set("status", status);
          const keyword = query.trim();
          if (keyword) params.set("q", keyword);
          const response = await adminFetch(api, `/api/admin/api-keys?${params.toString()}`, { signal: controller.signal });
          if (!response.ok) throw new Error(await readLoadError(response, "api-keys"));
          const payload = (await response.json()) as APIKeyListPage;
          if (controller.signal.aborted) return;
          if (!payload.pagination) {
            // Fixtures and older servers may answer without pagination metadata;
            // fall back to the bulk list so filtering keeps working.
            setPageData(null);
            return;
          }
          const pageCount = Math.max(1, payload.pagination.total_pages);
          if (payload.pagination.page > pageCount) {
            setPage(pageCount);
            return;
          }
          setPageData(payload);
        } catch (reason) {
          if (controller.signal.aborted || isAuthExpiredError(reason)) return;
          onError(reason instanceof Error ? reason.message : tx("连接失败"));
        }
      })();
    }, 250);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [adminToken, currentUser, activeView, api, status, page, pageSize, query, dataKeys, onError]);

  const pagination = useMemo<PaginationState | null>(() => {
    if (!pageData) return null;
    const { pagination: meta } = pageData;
    return {
      page: meta.page,
      pageSize: meta.page_size,
      pageCount: Math.max(1, meta.total_pages),
      startIndex: meta.total === 0 ? 0 : (meta.page - 1) * meta.page_size,
      endIndex: Math.min(meta.total, meta.page * meta.page_size),
      setPage: (nextPage) => setPage(Math.max(1, nextPage)),
      setPageSize: (nextPageSize) => {
        setPageSize(nextPageSize);
        setPage(1);
      },
    };
  }, [pageData]);

  return {
    status,
    setStatus: (value: string) => {
      setStatus(value);
      setPage(1);
    },
    pageData,
    pagination,
    total: pageData ? pageData.pagination.total : undefined,
  };
}