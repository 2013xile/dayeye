// Keep the name rules in sync with validKey in server/secrets.go.
const reserved = new Set([
  "SOCKET",
  "DATA_DIR",
  "ORIGIN",
  "DEMO_MODE",
  "ADDR",
  "CONFIG",
  "LOG_FORMAT",
  "PATH",
  "HTTP_PROXY",
  "HTTPS_PROXY",
  "NO_PROXY",
  "ALL_PROXY",
  "GODEBUG",
  "SSL_CERT_FILE",
  "SSL_CERT_DIR",
  "DATABASE_URL",
  "RES_OPTIONS",
  "HOSTALIASES",
]);

export function validKey(key: string) {
  return (
    /^[A-Z_][A-Z0-9_]{0,63}$/.test(key) &&
    !/^(DAYEYE_|LD_)/.test(key) &&
    !reserved.has(key)
  );
}

export function validValue(value: string) {
  return value !== "" && !/[\r\n\0]/.test(value) && [...value].length <= 8192;
}

export function parseEnv(source: string) {
  const variables: { key: string; value: string }[] = [];
  const seen = new Set<string>();
  const errors: {
    line: number;
    reason: "pair" | "key" | "duplicate" | "quote" | "value";
  }[] = [];
  source.split(/\r\n?|\n/).forEach((raw, i) => {
    const text = raw.trim();
    if (!text || text.startsWith("#")) return;
    const line = i + 1;
    const separator = text.indexOf("=");
    if (separator < 0) return errors.push({ line, reason: "pair" });
    const key = text.slice(0, separator).trim();
    if (!validKey(key)) return errors.push({ line, reason: "key" });
    if (seen.has(key)) return errors.push({ line, reason: "duplicate" });
    let value = text.slice(separator + 1).trim();
    if (value.startsWith('"') || value.startsWith("'")) {
      if (value.length < 2 || !value.endsWith(value[0]))
        return errors.push({ line, reason: "quote" });
      value = value.slice(1, -1);
    }
    if (!validValue(value)) return errors.push({ line, reason: "value" });
    seen.add(key);
    variables.push({ key, value });
  });
  return { variables, errors };
}
