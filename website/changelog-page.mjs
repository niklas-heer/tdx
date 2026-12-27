// Turns the list in changelog.mjs into the page at /changelog. Anything wrong
// with the list stops the build, so a release cannot ship without its entry.
const REPO = "https://github.com/niklas-heer/tdx";
const KINDS = { new: "New", changed: "Changed", fixed: "Fixed", security: "Security" };
const FIELDS = ["version", "date", "title", "before", ...Object.keys(KINDS)];
// These versions have a tag but no published release to link to.
const UNPUBLISHED = { "0.3.0": `${REPO}/compare/v0.2.4...v0.3.0` };

const escape = (text) =>
  text.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);

/** Plain text with `code` and [text](https://...) as HTML. Throws on anything unclosed. */
export function inline(text) {
  const token = /`([^`]+)`|\[((?:`[^`]+`|[^`[\]])+)\]\((https:\/\/[^\s()]+)\)|([`[\]])|[^`[\]]+/g;
  return text.replace(token, (all, code, label, url, stray) => {
    if (stray)
      throw Error(`unbalanced ${stray} in "${text}". Use \`code\` or [text](https://...), and put literal brackets in code`);
    if (code) return `<code>${escape(code)}</code>`;
    if (url) return `<a href="${escape(url)}">${inline(label)}</a>`;
    return escape(all);
  });
}

const parts = (version) => version.split(".").map(Number);
const compare = (a, b) => parts(a).reduce((order, n, i) => order || n - parts(b)[i], 0);
const realDate = (date) =>
  /^\d{4}-\d{2}-\d{2}$/.test(date) && new Date(date + "T00:00:00Z").toJSON()?.slice(0, 10) === date;

/** Throws when the list is out of order, incomplete or behind the version in tdx.toml. */
export function check(releases, version) {
  if (!releases.length) throw Error("website/changelog.mjs has no releases");
  releases.forEach((release, i) => {
    const fail = (problem) => {
      throw Error(`website/changelog.mjs, ${release.version ?? `entry ${i + 1}`}: ${problem}`);
    };
    if (!/^\d+\.\d+\.\d+$/.test(release.version)) fail("the version must look like 1.2.3");
    if (!realDate(release.date)) fail(`"${release.date}" is not a date like 2026-12-16`);
    for (const field of Object.keys(release)) if (!FIELDS.includes(field)) fail(`unknown field "${field}"`);
    for (const field of ["before", ...Object.keys(KINDS)])
      if (field in release && !(Array.isArray(release[field]) && release[field].length))
        fail(`"${field}" must be a list with at least one line, or be left out`);
    if (!Object.keys(KINDS).some((kind) => kind in release)) fail("the release lists no changes");
    for (const text of [release.title, ...FIELDS.slice(3).flatMap((field) => release[field] ?? [])]) {
      if (typeof text !== "string" || !text.trim()) fail("a title or line is empty");
      try {
        inline(text);
      } catch (e) {
        fail(e.message);
      }
    }
    const newer = releases[i - 1];
    if (newer && compare(newer.version, release.version) <= 0)
      fail(`it must be older than the entry above it, ${newer.version}`);
    if (newer && newer.date < release.date) fail(`${release.date} is later than ${newer.version} above it, ${newer.date}`);
  });
  if (releases[0].version !== version)
    throw Error(
      `website/changelog.mjs starts with ${releases[0].version}, but tdx.toml has ${version}. Add the entry for ${version} at the top`,
    );
}

// Thanks are not a change, so they get no box.
const items = (lines) => `<ul>${lines
  .map((line) => `\n            <li${line.startsWith("Thanks to ") ? ' class="thanks"' : ""}>${inline(line)}</li>`)
  .join("")}\n          </ul>`;

function article(release, latest) {
  const { version, date, title, before } = release;
  const notes = UNPUBLISHED[version]
    ? `<a href="${UNPUBLISHED[version]}">Code changes<span class="sr"> in ${version}</span></a>`
    : `<a href="${REPO}/releases/tag/v${version}">Full notes<span class="sr"> for ${version}</span></a>`;
  return `
        <article class="release${latest ? " latest" : ""}" id="v${version}">
          <h2>
            <a class="number" href="#v${version}"><span class="mark" aria-hidden="true"></span>${version}</a>
            <span class="title">${inline(title)}</span>
          </h2>
          <p class="meta"><time datetime="${date}">${date}</time> ${notes}${latest ? ` <a href="#v${version}">Permalink</a>` : ""}</p>${
            before
              ? `
          <div class="before term">
          <h3>Before you upgrade</h3>
          ${items(before)}
          </div>`
              : ""
          }${Object.entries(KINDS)
            .filter(([kind]) => release[kind])
            .map(
              ([kind, name]) => `
          <div class="kind">
          <h3>${name}</h3>
          ${items(release[kind])}
          </div>`,
            )
            .join("")}
        </article>`;
}

function index(releases) {
  const years = [...new Set(releases.map((release) => release.date.slice(0, 4)))];
  return years
    .map((year) => {
      const rows = releases
        .filter((release) => release.date.startsWith(year))
        .map(
          ({ version, title, before }) => `
              <li><a href="#v${version}"><span class="box" aria-hidden="true"></span><b>${version}</b>${
                before ? '<span class="flag"><span aria-hidden="true">!</span><span class="sr"> has notes to read before you upgrade</span></span>' : ""
              } <span class="about">${inline(title).replace(/<\/?a\b[^>]*>/g, "")}</span></a></li>`,
        );
      return `
            <h3>${year}</h3>
            <ol>${rows.join("")}
            </ol>`;
    })
    .join("");
}

/** The finished page from public/changelog.html. */
export function page(template, releases, version) {
  check(releases, version);
  const fill = {
    version,
    count: releases.length,
    latest: article(releases[0], true),
    older: releases.slice(1).map((release) => article(release)).join("\n"),
    index: index(releases),
    options: releases.map((release) => `\n                <option>${release.version}</option>`).join(""),
  };
  return template.replace(/\{\{(\w+)\}\}/g, (all, name) => {
    if (!(name in fill)) throw Error(`changelog.html has an unknown placeholder ${all}`);
    return fill[name];
  });
}
