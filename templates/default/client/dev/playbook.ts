import { chapters } from "./guide.json";

export function getPlaybook(en: boolean) {
  return chapters.map(({ id, ...chapter }) => ({
    id,
    ...chapter[en ? "en" : "zh"],
  }));
}

export type Chapter = ReturnType<typeof getPlaybook>[number];
export type PromptCard = Chapter["prompts"][number];
