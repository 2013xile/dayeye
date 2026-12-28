import { Button as BaseButton } from "@base-ui/react/button";
import { ChevronDown, Copy, X } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "../ui/components/button";
import { Input } from "../ui/components/input";
import { useLocale } from "../lib";
import {
  getPlaybook,
  type Chapter,
  type GuideBlock,
  type PromptCard,
} from "./playbook";
import "./guide.css";

function search(chapters: Chapter[], query: string) {
  const term = query.trim().toLowerCase();
  return chapters.filter(({ title, summary, prompts, sections }) =>
    [
      title,
      summary,
      ...sections.flatMap((s) => [
        s.heading,
        ...s.blocks.flatMap((block) =>
          "items" in block && block.items ? block.items : [block.text],
        ),
      ]),
      ...prompts.flatMap((card) => [card.title, card.prompt]),
    ].some((text) => text.toLowerCase().includes(term)),
  );
}

function inline(text: string, openChapter: (id: string) => void) {
  return text
    .split(/(`[^`]+`|\[[^\]]+\]\((?:https?:\/\/|\/(?:zh\/|ja\/)?docs\/)[^\s)]+\))/g)
    .map((part, index) => {
      if (index % 2 === 0) return part;
      if (part.startsWith("`"))
        return <code key={index}>{part.slice(1, -1)}</code>;
      const split = part.indexOf("](");
      const href = part.slice(split + 2, -1);
      if (href.startsWith("/")) {
        return (
          <BaseButton
            key={index}
            className="underline underline-offset-3"
            onClick={() => openChapter(href.split("/").at(-1)!)}
          >
            {part.slice(1, split)}
          </BaseButton>
        );
      }
      return (
        <a
          key={index}
          href={href}
          target="_blank"
          rel="noopener noreferrer"
        >
          {part.slice(1, split)}
        </a>
      );
    });
}

function Block({
  block,
  openChapter,
}: {
  block: GuideBlock;
  openChapter: (id: string) => void;
}) {
  if ("items" in block && block.items) {
    const List = block.kind === "ol" ? "ol" : "ul";
    return (
      <List>
        {block.items.map((item, i) => (
          <li key={i}>{inline(item, openChapter)}</li>
        ))}
      </List>
    );
  }
  if ("lang" in block) {
    return (
      <pre>
        <code className={"language-" + block.lang}>{block.text}</code>
      </pre>
    );
  }
  const Tag =
    block.kind === "blockquote" || block.kind === "h4" ? block.kind : "p";
  return <Tag>{inline(block.text, openChapter)}</Tag>;
}

async function copyText(text: string, button: HTMLButtonElement) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    // Keep the selection inside the modal when clipboard access is unavailable.
    const field = document.createElement("textarea");
    field.value = text;
    field.style.position = "fixed";
    field.style.opacity = "0";
    button.after(field);
    try {
      field.select();
      return document.execCommand("copy");
    } finally {
      field.remove();
      button.focus({ preventScroll: true });
    }
  }
}

function Card({ card }: { card: PromptCard }) {
  const { t } = useLocale();
  const [result, setResult] = useState<boolean | null>(null);
  const timer = useRef<number>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);
  return (
    <section className="guide-card">
      <div className="guide-card-head">
        <h3 className="guide-card-title">{card.title}</h3>
        <Button
          type="button"
          variant="outline"
          className="guide-copy"
          onClick={async (e) => {
            const copied = await copyText(card.prompt, e.currentTarget);
            setResult(copied);
            window.clearTimeout(timer.current);
            timer.current = window.setTimeout(() => setResult(null), 1400);
          }}
        >
          <Copy size={13} />
          <span aria-live="polite">
            {result === null
              ? t("复制", "Copy")
              : result
                ? t("已复制", "Copied")
                : t("复制失败", "Copy failed")}
          </span>
        </Button>
      </div>
      <div className="guide-card-body">
        <pre>{card.prompt}</pre>
      </div>
    </section>
  );
}

export default function Guide() {
  const { en, t } = useLocale();
  const dialog = useRef<HTMLDialogElement>(null);
  const chapters = getPlaybook(en);
  const [selected, select] = useState(chapters[0].id);
  const [query, setQuery] = useState("");
  const [expanded, expand] = useState(false);
  const matches = search(chapters, query);
  const active =
    matches.find((chapter) => chapter.id === selected) ?? matches[0];

  function openChapter(id: string) {
    setQuery("");
    select(id);
    expand(false);
  }

  useLayoutEffect(() => {
    const drawer = dialog.current!;
    const open = () => drawer.showModal();
    function shortcut(event: KeyboardEvent) {
      if (event.key !== "?" || event.repeat || event.defaultPrevented) return;
      const target = document.activeElement;
      if (
        target?.matches("input, textarea") ||
        (target instanceof HTMLElement && target.isContentEditable)
      )
        return;
      event.preventDefault();
      if (drawer.open) drawer.close();
      else open();
    }
    window.addEventListener("dayeye:open-guide", open);
    window.addEventListener("keydown", shortcut);
    return () => {
      window.removeEventListener("dayeye:open-guide", open);
      window.removeEventListener("keydown", shortcut);
    };
  }, []);

  return (
    <>
      <BaseButton
        type="button"
        className="edge-dock"
        aria-haspopup="dialog"
        aria-keyshortcuts="?"
        onClick={() => dialog.current?.showModal()}
      >
        <span className="edge-dock-dot" />
        <span className="edge-dock-label">{t("指南", "GUIDE")}</span>
        <kbd className="edge-dock-kbd" aria-hidden="true">
          ?
        </kbd>
      </BaseButton>
      <dialog
        ref={dialog}
        className="guide-drawer"
        aria-labelledby="guide-title"
        onClose={() => expand(false)}
        onKeyDown={(event) => {
          if (event.key === "Escape") {
            event.stopPropagation();
            event.preventDefault();
            event.currentTarget.close();
          }
        }}
        onClick={(event) => {
          if (event.target === event.currentTarget) event.currentTarget.close();
          if (
            !(event.target as Element).closest(
              ".drawer-nav, .drawer-mobile-toc",
            )
          )
            expand(false);
        }}
      >
        <div className="drawer-head">
          <div className="drawer-head-left">
            <h2 id="guide-title" className="drawer-title">
              Dayeye Guide
            </h2>
            <span className="dev-chip">
              {import.meta.env.DEV ? "DEV" : "DEMO"}
            </span>
            <span className="drawer-sub">
              {t("开发与演示环境", "Development and demo previews")}
            </span>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-label={t("关闭", "Close")}
            onClick={() => dialog.current?.close()}
          >
            <X size={16} />
          </Button>
        </div>
        <div className="drawer-search">
          <Input
            type="search"
            aria-label={t("搜索指南", "Search guides")}
            placeholder={t("搜索指南...", "Search guides...")}
            value={query}
            onChange={(event) => {
              const value = event.target.value;
              const results = search(chapters, value);
              setQuery(value);
              if (results.length && !results.some((ch) => ch.id === selected))
                select(results[0].id);
              expand(Boolean(value.trim()) && results.length > 1);
            }}
          />
        </div>
        <div className="drawer-body">
          <BaseButton
            type="button"
            className="drawer-mobile-toc"
            aria-controls="guide-nav"
            aria-expanded={expanded}
            onClick={() => expand(!expanded)}
            disabled={!active}
          >
            <span className="drawer-mobile-toc-left">
              <span className="drawer-mobile-toc-label">
                {t("目录", "Chapters")}
              </span>
              <span className="drawer-mobile-toc-current">
                {active?.title ?? t("无", "None")}
              </span>
            </span>
            <ChevronDown size={15} />
          </BaseButton>
          <nav
            id="guide-nav"
            aria-label={t("目录", "Chapters")}
            className={expanded ? "drawer-nav mobile-open" : "drawer-nav"}
          >
            {matches.map((ch) => (
              <BaseButton
                key={ch.id}
                type="button"
                className="drawer-nav-btn"
                aria-current={active === ch ? "page" : undefined}
                onClick={() => {
                  select(ch.id);
                  expand(false);
                }}
              >
                {ch.title}
              </BaseButton>
            ))}
          </nav>
          <article key={active?.id} className="drawer-article">
            {active ? (
              <>
                <div className="article-head">
                  <h2>{active.title}</h2>
                  <p>{active.summary}</p>
                </div>
                <h3 className="guide-prompts">
                  {t("Agent 提示词", "Agent Prompts")}
                </h3>
                {active.prompts.map((card) => (
                  <Card key={card.title} card={card} />
                ))}
                {active.sections.map(({ heading, blocks }) => (
                  <section className="guide-section" key={heading}>
                    <h3>{inline(heading, openChapter)}</h3>
                    {blocks.map((block, index) => (
                      <Block
                        key={index}
                        block={block}
                        openChapter={openChapter}
                      />
                    ))}
                  </section>
                ))}
              </>
            ) : (
              <p className="guide-empty">{t("无匹配项。", "No matches.")}</p>
            )}
          </article>
        </div>
        <div className="drawer-foot">
          <span>.agents/skills/</span>
          <span>? / Esc</span>
        </div>
      </dialog>
    </>
  );
}
