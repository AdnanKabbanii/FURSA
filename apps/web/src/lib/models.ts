// Display names for the model keys the API reports.
export const modelNames: Record<string, string> = {
  "gpt-6-luna": "GPT-6 Luna", "gpt-6.1-sol": "GPT-6.1 Sol", "claude-sonnet-5-5": "Claude Sonnet 5.5",
  "claude-haiku-5-5": "Claude Haiku 5.5", "claude-opus-5-5": "Claude Opus 5.5",
};

export const modelName = (key: string) => modelNames[key] ?? key;
