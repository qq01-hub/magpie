// Pi Bot 0.1.1's handling of a pibot://provider/import link, copied from
// its source (github.com/w01fb0ss/PiBot, tag v0.1.1):
// parseProviderImportUrl from apps/desktop/src/main/window/provider-import-url.ts,
// parseProviderImportEndpoint, importedMagpieRoute and ProviderImportRequestSchema
// from packages/protocol-base/src/providers/import-link.ts (zod written out by hand),
// and importConfig's route id prefix and deterministic sha256 from
// packages/models/src/brain/settings/provider-import.ts.
// TestPiBotLinkParsedAs0_1_1 runs it with the link as argv[2] and reads the JSON.
const { createHash } = require("node:crypto");

const PROVIDER_IMPORT_LINK_LIMIT = 16384;
const IMPORTED_PROVIDER_PREFIX = "provider-link-";
const IMPORTED_MAGPIE_PREFIX = `${IMPORTED_PROVIDER_PREFIX}magpie-`;
const prefix = /^pibot:\/\/provider\/import(?=[?#]|$)/i;
const modelIdRe = /^[A-Za-z0-9][A-Za-z0-9._:/@+~-]{0,199}$/;

function isLabel(value, maximum) {
  return (
    typeof value === "string" &&
    value.length >= 1 &&
    value.length <= maximum &&
    value === value.trim() &&
    !/[\p{Cc}\p{Cf}]/u.test(value)
  );
}

function isPrivateIpv4(host) {
  if (!/^\d+\.\d+\.\d+\.\d+$/.test(host)) return false;
  const [a, b = -1] = host.split(".").map(Number);
  return a === 10 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168);
}

function loopbackProviderHost(host) {
  return host === "localhost" || host === "[::1]" || /^127(?:\.\d+){3}$/.test(host);
}

function parseProviderImportEndpoint(value, api) {
  if (typeof value !== "string" || !/^https?:\/\/[^/]+/i.test(value) || /[\s\\?#\p{Cc}\p{Cf}]/u.test(value)) return;
  if (value.split("/", 3)[2]?.includes("@")) return;
  if (!URL.canParse(value)) return;
  const url = new URL(value);
  if (url.username || url.password || url.search || url.hash || url.port === "0") return;
  if (api === "openai-completions") {
    const m = /^\/(v\d+[a-z0-9-]*)(?:\/|$)/i.exec(url.pathname);
    if (m && m[1].toLowerCase() !== "v1") return;
  }
  const host = url.hostname;
  if (
    url.protocol !== "https:" &&
    !(loopbackProviderHost(host) || isPrivateIpv4(host) || /^\[f[cd][a-f0-9]{2}:/i.test(host))
  )
    return;
  return url;
}

function importedMagpieRoute(config) {
  if (config.name.toLowerCase() !== "magpie" || config.api !== "openai-completions") return false;
  const url = parseProviderImportEndpoint(config.baseUrl);
  return (
    url?.protocol === "http:" &&
    url.hostname !== "localhost" &&
    loopbackProviderHost(url.hostname) &&
    /^\/v1\/?$/.test(url.pathname)
  );
}

function parseProviderImportUrl(value) {
  const refused = { status: "refused" };
  if (
    !prefix.test(value) ||
    value.length > PROVIDER_IMPORT_LINK_LIMIT ||
    /[\s\\#\p{Cc}\p{Cf}]|%(?![0-9a-f]{2})/iu.test(value) ||
    !URL.canParse(value)
  )
    return refused;

  const url = new URL(value);
  const named = (text) => (isLabel(text, 120) ? { status: "refused", name: text } : refused);
  const keys = new Set(["name", "chat", "anthropic", "gemini", "models", "model", "scope", "key"]);
  const query = new Map();
  for (const [k, text] of url.searchParams) {
    if (!keys.has(k) || query.has(k) || text.includes("\uFFFD")) return refused;
    query.set(k, text);
  }
  const routes = [
    ["chat", "openai-completions"],
    ["anthropic", "anthropic-messages"],
    ["gemini", "google-generative-ai"],
  ];
  const endpoints = [];
  for (const [field, api] of routes) {
    const raw = query.get(field);
    if (raw === undefined) continue;
    if (raw.length > 2048) return named(url.searchParams.get("name"));
    const ep = parseProviderImportEndpoint(raw, api);
    if (!ep) return named(url.searchParams.get("name"));
    endpoints.push({ baseUrl: ep.href, api });
  }
  const endpoint = endpoints[0];
  if (!endpoint) return named(url.searchParams.get("name"));

  const name = query.get("name");
  const model = query.get("model");
  const models = [...new Set(query.get("models")?.split(",") ?? (model ? [model] : []))];
  const scope = query.get("scope") ?? "default";
  const key = query.get("key");

  const validScope = scope === "default" || (isLabel(scope, 204) && /^bot:\S.*$/u.test(scope));
  const validKey =
    key === undefined ||
    (typeof key === "string" && key.length >= 1 && key.length <= 4096 && key === key.trim() && !/\p{Cc}/u.test(key));
  const validModels =
    models.length >= 1 &&
    models.length <= 100 &&
    models.every((id) => typeof id === "string" && modelIdRe.test(id)) &&
    typeof model === "string" &&
    modelIdRe.test(model) &&
    models.includes(model);

  if (
    !isLabel(name, 120) ||
    endpoint.baseUrl.length > 2048 ||
    !parseProviderImportEndpoint(endpoint.baseUrl, endpoint.api) ||
    !validScope ||
    !validKey ||
    !validModels
  )
    return named(url.searchParams.get("name"));

  const request = {
    name,
    baseUrl: endpoint.baseUrl,
    api: endpoint.api,
    model,
    models,
    scope,
    ...(key !== undefined ? { key } : {}),
  };
  return { status: "review", request };
}

const intent = parseProviderImportUrl(process.argv[2] ?? "");
const out = { intent, importedMagpie: false, providerId: null };
if (intent.status === "review") {
  const req = intent.request;
  const magpie = importedMagpieRoute(req);
  out.importedMagpie = magpie;
  const digest = createHash("sha256")
    .update(JSON.stringify([req.name, req.api, req.baseUrl]))
    .digest("hex");
  const idPrefix = !req.key && magpie ? IMPORTED_MAGPIE_PREFIX : IMPORTED_PROVIDER_PREFIX;
  out.providerId = req.key ? `${idPrefix}<uuid>` : `${idPrefix}${digest}`;
}
process.stdout.write(JSON.stringify(out));
