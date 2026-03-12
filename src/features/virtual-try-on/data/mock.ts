import presetModel1 from "@/assets/images/models/1.png";
import presetModel2 from "@/assets/images/models/2.png";
import presetModel3 from "@/assets/images/models/3.png";

import type {
  FeatureNavItem,
  FitPriority,
  GarmentType,
  TryOnPresetModel,
  TryOnPreset,
} from "../types";

export const featureNavItems: FeatureNavItem[] = [
  {
    key: "virtual-try-on",
    title: "AI 试衣",
    description: "上传模特图与服饰图，生成试衣预览。",
    status: "active",
  },
  {
    key: "wardrobe",
    title: "数字衣橱",
    description: "沉淀服装素材、标签和常用搭配。",
    status: "active",
  },
  {
    key: "history",
    title: "生成历史",
    description: "管理最近试衣结果与版本对比。",
    status: "planned",
  },
  {
    key: "studio",
    title: "视频工作台",
    description: "按时间轴配置人物、场景、镜头和文案，逐镜头生成快照。",
    status: "active",
  },
];

export const garmentTypeOptions: Array<{ value: GarmentType; label: string }> =
  [
    { value: "tops", label: "上衣" },
    { value: "outerwear", label: "外套" },
    { value: "dress", label: "连衣裙" },
    { value: "bottoms", label: "下装" },
    { value: "full_body", label: "全身穿搭" },
    { value: "accessories", label: "饰品" },
  ];

export const fitPriorityOptions: Array<{ value: FitPriority; label: string }> =
  [
    { value: "fidelity", label: "细节保真" },
    { value: "balanced", label: "平衡效果" },
    { value: "stylized", label: "风格优先" },
  ];

export const garmentTypeLabels: Record<GarmentType, string> = {
  tops: "上衣",
  outerwear: "外套",
  dress: "连衣裙",
  bottoms: "下装",
  full_body: "全身穿搭",
  accessories: "饰品",
};

export const fitPriorityLabels: Record<FitPriority, string> = {
  fidelity: "细节保真",
  balanced: "平衡效果",
  stylized: "风格优先",
};

export const tryOnPresets: TryOnPreset[] = [
  {
    id: "catalog-clean",
    title: "电商标准图",
    prompt: "保持人物面部、姿态和背景稳定，让服装版型自然贴合，适合电商展示。",
    garmentType: "tops",
    fitPriority: "fidelity",
    strength: 82,
  },
  {
    id: "street-style",
    title: "街头感试衣",
    prompt: "保留人物主体，增强服装层次与垂坠感，画面更有穿搭氛围。",
    garmentType: "outerwear",
    fitPriority: "balanced",
    strength: 68,
  },
  {
    id: "editorial",
    title: "大片风格",
    prompt: "在不破坏服装结构的前提下增强风格表达，让成片更有杂志感。",
    garmentType: "dress",
    fitPriority: "stylized",
    strength: 74,
  },
  {
    id: "full-look",
    title: "整套穿搭",
    prompt: "保持人物主体稳定，让上下装作为完整穿搭一起替换，突出整体廓形、层次和比例关系。",
    garmentType: "full_body",
    fitPriority: "balanced",
    strength: 76,
  },
  {
    id: "accessory-styling",
    title: "饰品试衣",
    prompt:
      "保持人物主体与现有穿搭稳定，让饰品以自然佩戴方式贴合人物，并突出材质、光泽与细节。",
    garmentType: "accessories",
    fitPriority: "balanced",
    strength: 72,
  },
];

export const presetModelOptions: TryOnPresetModel[] = [
  {
    id: "preset-model-1",
    title: "预设模特女1",
    fileName: "1.png",
    previewUrl: presetModel1,
  },
  {
    id: "preset-model-2",
    title: "预设模特女2",
    fileName: "2.png",
    previewUrl: presetModel2,
  },
  {
    id: "preset-model-3",
    title: "预设模特男1",
    fileName: "3.png",
    previewUrl: presetModel3,
  },
];

export const workspaceGoals = [
  "先完成 AI 试衣 MVP，再接历史记录与数字衣橱。",
  "保持三栏工作台结构，后续功能可直接挂进左侧菜单。",
  "输入与预览分离，方便以后接入真实模型接口。",
];
