import { siOpenstreetmap } from "simple-icons";
import { Icon } from "@/components/icon";

// Mark for a data source. Sources whose terms do not allow their logo get a
// neutral icon instead: ILO forbids logo use and the World Bank forbids
// implied endorsement. OpenStreetMap's mark is used with attribution.
export function SourceMark({ id }: { id: string }) {
  if (id === "osm_overpass") {
    return (
      <svg viewBox="0 0 24 24" role="img" aria-label="OpenStreetMap" className="source-mark">
        <path d={siOpenstreetmap.path} fill={`#${siOpenstreetmap.hex}`} />
      </svg>
    );
  }
  if (id === "worldbank_wdi") return <Icon name="bank" weight="duotone" className="source-mark" />;
  if (id === "ilostat") return <Icon name="briefcase" weight="duotone" className="source-mark" />;
  return <Icon name="layers" weight="duotone" className="source-mark" />;
}
