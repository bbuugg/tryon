import { Sparkles } from "lucide-react";
import {
    Link
} from "react-router";

import { Button } from "@/components/ui/button";
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card";

type FeaturePlaceholderPageProps = {
  title: string;
  description: string;
};

export function FeaturePlaceholderPage({
  title,
  description,
}: FeaturePlaceholderPageProps) {
  return (
    <div className="mx-auto flex min-h-[calc(100vh-10rem)] max-w-3xl items-center justify-center">
      <Card className="w-full rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardHeader>
          <div className="flex items-center gap-2 text-primary">
            <Sparkles className="size-4" />
            <span className="text-sm font-medium">模块建设中</span>
          </div>
          <CardTitle className="text-2xl">{title}</CardTitle>
          <CardDescription className="text-sm leading-6">
            {description}
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap items-center gap-3">
          <Button asChild>
            <Link to="/try-on">先去 AI 试衣</Link>
          </Button>
          <p className="text-sm text-muted-foreground">
            公共布局和路由已就绪，后续可以直接在这个路由下接入真实业务页面。
          </p>
        </CardContent>
      </Card>
    </div>
  );
}
