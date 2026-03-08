import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

type AgreementConsentDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  onConfirm: () => void
}

export function AgreementConsentDialog({
  open,
  onOpenChange,
  onConfirm,
}: AgreementConsentDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton={false}
        className="w-[min(94vw,820px)] max-w-2xl gap-0 overflow-hidden rounded-3xl p-0"
      >
        <div className="border-b border-border/50 px-6 py-5 sm:px-7">
          <DialogHeader>
            <DialogTitle>隐私政策与免责声明</DialogTitle>
            <DialogDescription>
              继续登录前，请先阅读以下说明。
            </DialogDescription>
          </DialogHeader>
        </div>

        <div className="max-h-[68vh] space-y-5 overflow-y-auto px-6 py-5 sm:px-7">
          <section className="space-y-2">
            <h3 className="text-sm font-semibold text-foreground">一、隐私政策</h3>
            <ul className="list-disc space-y-2 pl-5 text-sm leading-6 text-muted-foreground">
              <li>我们会处理你的登录身份信息、上传的模特图/服饰图、提示词、生成结果、任务记录与积分记录，用于身份校验、生成试穿结果、保存历史记录及保障服务安全。</li>
              <li>为完成 AI 生成流程，相关图片与任务参数可能会发送至第三方 AI 服务商进行处理；我们会按业务需要保存必要的任务与结果数据。</li>
              <li>请勿上传包含未授权肖像、他人隐私、身份证件、违法违规或其他你无权处理的内容。</li>
            </ul>
          </section>

          <section className="space-y-2">
            <h3 className="text-sm font-semibold text-foreground">二、免责声明</h3>
            <ul className="list-disc space-y-2 pl-5 text-sm leading-6 text-muted-foreground">
              <li>AI 生成结果仅供展示、参考与体验使用，不保证与真实穿着效果、材质、版型、颜色或细节完全一致。</li>
              <li>你应确保对上传内容拥有合法、完整、充分的使用权；如因侵权、违规或违法上传产生争议与损失，由上传者自行承担责任。</li>
              <li>因模型局限、网络波动、第三方服务异常或不可抗力造成的生成偏差、失败、延迟或中断，平台将在法律允许范围内尽量免责。</li>
            </ul>
          </section>

          <div className="rounded-2xl bg-muted/40 px-4 py-3 text-xs leading-6 text-muted-foreground">
            点击“继续登录”即表示你已阅读并理解上述隐私政策与免责声明，随后将跳转到登录页面。
          </div>
        </div>

        <DialogFooter className="border-t border-border/50 px-6 py-4 sm:px-7">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            暂不登录
          </Button>
          <Button type="button" onClick={onConfirm}>
            继续登录
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}