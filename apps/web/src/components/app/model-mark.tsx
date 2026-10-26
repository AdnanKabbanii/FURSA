import { siClaude } from "simple-icons";
import { Icon } from "@/components/icon";

// Mark for an AI provider. OpenAI's logo is not available under an open
// licence, so its models use a neutral chip icon; the name is shown beside it.
export function ModelMark({ provider }: { provider: string }) {
  if (provider === "anthropic") {
    return (
      <svg viewBox="0 0 24 24" role="img" aria-label="Claude" className="model-mark">
        <path d={siClaude.path} fill={`#${siClaude.hex}`} />
      </svg>
    );
  }
  return <Icon name="cpu" weight="duotone" className="model-mark" />;
}
