import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useNavigate } from "react-router-dom";
import { useCreatePlan } from "@/hooks/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

const schema = z.object({
  title: z.string().min(1, "タイトルを入力してください"),
  description: z.string().optional(),
  destination: z.string().optional(),
  start_date: z.string().optional(),
  end_date: z.string().optional(),
  budget: z.number().positive().optional(),
  visibility: z.enum(["public", "private", "limited"]),
});

type FormData = z.infer<typeof schema>;

export function CreatePlanPage() {
  const navigate = useNavigate();
  const createPlan = useCreatePlan();

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<FormData>({
    resolver: zodResolver(schema),
    defaultValues: { visibility: "public" },
  });

  const onSubmit = async (data: FormData) => {
    const plan = await createPlan.mutateAsync({
      title: data.title,
      description: data.description || undefined,
      destination: data.destination || undefined,
      start_date: data.start_date || undefined,
      end_date: data.end_date || undefined,
      budget: data.budget || undefined,
      visibility: data.visibility,
    });
    navigate(`/plans/${plan.id}`);
  };

  return (
    <div className="max-w-2xl mx-auto">
      <Card>
        <CardHeader>
          <CardTitle className="text-2xl">新しいプラン</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            {createPlan.isError && (
              <p className="text-sm text-red-500">プランの作成に失敗しました</p>
            )}
            <div className="space-y-2">
              <Label htmlFor="title">タイトル *</Label>
              <Input id="title" {...register("title")} />
              {errors.title && (
                <p className="text-sm text-red-500">{errors.title.message}</p>
              )}
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">説明</Label>
              <textarea
                id="description"
                className="flex min-h-[80px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                {...register("description")}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="destination">行き先</Label>
              <Input id="destination" {...register("destination")} />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label htmlFor="start_date">開始日</Label>
                <Input
                  id="start_date"
                  type="date"
                  {...register("start_date")}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="end_date">終了日</Label>
                <Input id="end_date" type="date" {...register("end_date")} />
              </div>
            </div>
            <div className="space-y-2">
              <Label htmlFor="budget">予算（円）</Label>
              <Input
                id="budget"
                type="number"
                {...register("budget", { valueAsNumber: true })}
              />
            </div>
            <div className="space-y-2">
              <Label>公開設定</Label>
              <Select
                value={watch("visibility")}
                onValueChange={(v) =>
                  setValue("visibility", v as "public" | "private" | "limited")
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="public">公開</SelectItem>
                  <SelectItem value="private">非公開</SelectItem>
                  <SelectItem value="limited">限定公開</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <Button type="submit" className="w-full" disabled={isSubmitting}>
              {isSubmitting ? "作成中..." : "プランを作成"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
