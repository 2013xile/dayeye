import { chapters } from "./guide.json";

export function getPlaybook(en: boolean) {
  return chapters.map(({ slug, ...chapter }) => ({
    id: slug,
    ...chapter[en ? "en" : "zh"],
  }));
}

export type Chapter = ReturnType<typeof getPlaybook>[number];
export type PromptCard = Chapter["prompts"][number];
export type GuideBlock = Chapter["sections"][number]["blocks"][number];
