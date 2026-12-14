import type { ElementType } from "react";
import {
  Car,
  Circle,
  Eye,
  Home,
  ShoppingBag,
  Star,
  Utensils,
} from "lucide-react";
import type { PlanActivityCategory } from "@/types/api";

export const categoryIcons: Record<PlanActivityCategory, ElementType> = {
  transport: Car,
  sightseeing: Eye,
  meal: Utensils,
  accommodation: Home,
  activity: Star,
  shopping: ShoppingBag,
  other: Circle,
};

export const categoryLabels: Record<PlanActivityCategory, string> = {
  transport: "移動",
  sightseeing: "観光",
  meal: "食事",
  accommodation: "宿泊",
  activity: "アクティビティ",
  shopping: "買い物",
  other: "その他",
};

export const categoryColors: Record<PlanActivityCategory, string> = {
  transport: "bg-blue-100 text-blue-700 border-blue-200",
  sightseeing: "bg-amber-100 text-amber-700 border-amber-200",
  meal: "bg-orange-100 text-orange-700 border-orange-200",
  accommodation: "bg-purple-100 text-purple-700 border-purple-200",
  activity: "bg-green-100 text-green-700 border-green-200",
  shopping: "bg-pink-100 text-pink-700 border-pink-200",
  other: "bg-gray-100 text-gray-700 border-gray-200",
};
