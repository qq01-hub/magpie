// A provider editor's compatibility requests under Advanced: DeepSeek's
// images once by file id (#5407), and StepFun's step-5 reasoning_content
// format (#8408). app.js imports this only when one is offered, so it
// weighs nothing on the core.
window.providerCompatRows = function ({ p, draft, at }) {
  const rows = [];
  if (p?.takesImageFiles) {
    const [itk, icb] = tick(t("Upload images once and send them by file id"), !draft.imageFilesOff);
    itk.classList.add("image-files");
    icb.onchange = () => { draft.imageFilesOff = !icb.checked; };
    rows.push(...field(t("Images"), itk, t("Off: an agent's images are sent inline on every turn.")));
  }
  if (p?.takesStepFunReasoningFormat) {
    const [stk, scb] = tick(t("StepFun reasoning compatibility"), !draft.stepFunReasoningFormatOff);
    stk.classList.add("stepfun-reasoning");
    scb.onchange = () => { draft.stepFunReasoningFormatOff = !scb.checked; };
    rows.push(...field(t("Reasoning format"), stk, t("Off: StepFun's generic reasoning field is left as it comes.")));
  }
  at.replaceWith(...rows);
};

window.providerCompatSave = function (body, p, draft) {
  if (p?.takesImageFiles) body.imageFilesOff = !!draft.imageFilesOff;
  if (p?.takesStepFunReasoningFormat) body.stepFunReasoningFormatOff = !!draft.stepFunReasoningFormatOff;
};
