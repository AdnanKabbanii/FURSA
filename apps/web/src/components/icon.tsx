import Image from "next/image";
import type { ComponentType } from "react";
import {
  Archive,
  ArrowCounterClockwise,
  ArrowLeft,
  ArrowRight,
  Bank,
  Briefcase,
  CheckCircle,
  CheckSquare,
  Clock,
  Code,
  Coins,
  Compass,
  Cpu,
  FileText,
  Flask,
  FolderOpen,
  ForkKnife,
  GearSix,
  Globe,
  GraduationCap,
  Hammer,
  Handshake,
  Headset,
  Info,
  Lightbulb,
  MapPin,
  Microphone,
  EnvelopeSimple,
  Megaphone,
  Moon,
  PenNib,
  PencilSimple,
  Question,
  Rocket,
  SignOut,
  Signpost,
  Sparkle,
  Stack,
  Sun,
  Target,
  Translate,
  Truck,
  UsersThree,
  Wallet,
} from "@phosphor-icons/react/dist/ssr";
import type { IconProps } from "@phosphor-icons/react";

export type IconName = "arrow" | "cpu" | "bank" | "briefcase" | "arrowBack" | "globe" | "document" | "check" | "checkCircle" | "compass" | "info" | "layers" | "sun" | "moon" | "folder" | "sparkle" | "settings" | "signOut" | "idea" | "rocket" | "edit" | "clock" | "wallet" | "target" | "mapPin" | "mail" | "flask" | "mic" | "archive" | "restore" | "question" | "signpost" | "users" | "skillSales" | "skillSoftware" | "skillDesign" | "skillMarketing" | "skillOperations" | "skillFinance" | "skillFood" | "skillEducation" | "skillLogistics" | "skillLanguages" | "skillCrafts" | "skillCustomerService";

const glyphs: Record<IconName, ComponentType<IconProps>> = {
  arrow: ArrowRight,
  bank: Bank,
  briefcase: Briefcase,
  arrowBack: ArrowLeft,
  globe: Globe,
  document: FileText,
  check: CheckSquare,
  checkCircle: CheckCircle,
  compass: Compass,
  cpu: Cpu,
  info: Info,
  layers: Stack,
  sun: Sun,
  moon: Moon,
  folder: FolderOpen,
  sparkle: Sparkle,
  settings: GearSix,
  signOut: SignOut,
  idea: Lightbulb,
  rocket: Rocket,
  edit: PencilSimple,
  clock: Clock,
  wallet: Wallet,
  target: Target,
  mapPin: MapPin,
  mail: EnvelopeSimple,
  flask: Flask,
  mic: Microphone,
  archive: Archive,
  restore: ArrowCounterClockwise,
  question: Question,
  signpost: Signpost,
  users: UsersThree,
  skillSales: Handshake,
  skillSoftware: Code,
  skillDesign: PenNib,
  skillMarketing: Megaphone,
  skillOperations: GearSix,
  skillFinance: Coins,
  skillFood: ForkKnife,
  skillEducation: GraduationCap,
  skillLogistics: Truck,
  skillLanguages: Translate,
  skillCrafts: Hammer,
  skillCustomerService: Headset,
};

export function Icon({ name, className = "", weight = "regular", ...props }: IconProps & { name: IconName }) {
  const Glyph = glyphs[name];
  return <Glyph weight={weight} aria-hidden="true" className={"icon " + className} {...props} />;
}

// Official symbol, one raster per theme; globals.css shows the one that matches.
export function BrandMark() {
  return (
    <>
      <Image className="brand-mark brand-mark-light" src="/brand/symbol-light.png" alt="" width={243} height={320} />
      <Image className="brand-mark brand-mark-dark" src="/brand/symbol-dark.png" alt="" width={245} height={320} />
    </>
  );
}
