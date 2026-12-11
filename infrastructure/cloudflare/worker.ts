interface Env {
  ASSETS: Fetcher;
  API_ORIGIN: string;
}
export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    if (url.pathname.startsWith("/api/")) {
      const upstream = new URL(url.pathname + url.search, env.API_ORIGIN);
      return fetch(new Request(upstream, request));
    }
    return env.ASSETS.fetch(request);
  },
};
