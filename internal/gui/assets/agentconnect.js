// Connecting an agent (askConnect and guideConnect in app.js), and the ask
// before a connect writes into a config other clients read too (#8523).
// Loaded when a connect starts, so the core stays below its script budget.

function askSharedConfig(a, connect) {
  const ed = el("div", "editor shared-config-ask");
  const head = el("div", "ehead");
  head.append(icon(a.icon), el("b", "", t("Write the shared Codex config?")));
  ed.append(head);
  ed.append(el("p", "lib-confirm", t(
    "Connecting {agent} adds magpie's models to {path}, which other clients using this Codex home also read. They can show models that magpie serves and that they cannot run",
    { agent: a.name, path: a.path || "~/.codex/config.toml" },
  )));
  const bar = el("div", "bar");
  const go = el("button", "text primary", t("Connect anyway"));
  go.onclick = async (event) => {
    event.stopPropagation();
    go.disabled = true;
    go.classList.add("busy");
    closeConfirmAsk();
    await connect();
  };
  const cancel = el("button", "text", t("Cancel"));
  cancel.onclick = cancelAsk;
  bar.append(el("span", "grow"), cancel, go);
  ed.append(bar);
  confirmAsk = ed;
  openModal(ed);
  $("#modal").classList.add("lib");
  cancel.focus(NO_SCROLL);
}

window.askConnectNow = function (a, s, e) {
  const connect = async () => {
    s.disabled = true;
    s.classList.add("on");
    try {
      state = await api("agents/connect/" + a.id, {});
      renderAgents();
      const msg = connectedSaid(a, state.connected);
      saidOk(msg, msg !== t("{agent} is connected to magpie", { agent: a.name }) ? 7000 : undefined);
    } catch (err) {
      s.disabled = false;
      s.classList.remove("on");
      // every model taken out of its list: the Pick that puts one back is
      // in a connected agent's row only, so its list opens here (塔哥 on
      // Discord: Grok Build, all hidden, then switched off, couldn't be
      // connected again)
      if (err.code === "all_hidden") {
        noneLeft(a);
        openAgentModels(a, s, e);
        return;
      }
      status(t(err.message), "err");
    }
  };
  return a.sharesConfigOnConnect ? askSharedConfig(a, connect) : connect();
};

window.guideConnectNow = async function (a, ev) {
  const connect = async () => {
    if (guideBusy) return;
    guideBusy = a.id;
    guideRedraw();
    try {
      state = await api("agents/connect/" + a.id, {});
      guideBusy = "";
      renderAgents();
      const msg = connectedSaid(a, state.connected);
      saidOk(msg, 7000);
    } catch (err) {
      guideBusy = "";
      guideRedraw();
      // every model taken out of its list: its list opens at its chip, as
      // at the row's switch (connectSwitch)
      const chip = err.code === "all_hidden" && document.querySelector(`.guide-agent[data-id="${CSS.escape(a.id)}"]`);
      if (chip) {
        noneLeft(a);
        openAgentModels(a, chip, ev);
        return;
      }
      status(t(err.message), "err");
    }
  };
  return a.sharesConfigOnConnect ? askSharedConfig(a, connect) : connect();
};
