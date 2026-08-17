# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

领用单会卡在一个再也动不了的状态，麻烦先帮我们定位原因，暂时不要改代码。

复现：
1. 一分队提交计划、审批、POST /api/plans/{id}/dispatch，正常生成派单和领用单（领用单是 pending_approval）
2. 调度员发现路线要调整，POST /api/plans/{id}/cancel 取消了计划（预留的设备退回仓库）
3. 站长没注意计划已经取消，还是点了审批：
   POST /api/requisitions/{id}/approve  {"approver_id":"chief-001"}
   → 400 {"error":"equipment issue failed: device \"eq-gps-001\" is in_stock, expected reserved"}
4. 之后这张领用单彻底废了：
   再审批 → 400 invalid requisition transition: approved -> approved
   驳回 POST /api/requisitions/{id}/reject → 400 invalid requisition transition: approved -> rejected

按预期，第 3 步发放设备失败之后这张领用单应该还停在 pending_approval：站长可以驳回它，
也可以等设备重新预留好之后再审批一次。现在它既不能发放也不能驳回，只能整条流程重新走一遍派单。

请先不要修改任何代码，只做定位。我们需要：
- 出问题的具体 Go 文件和具体符号
- 该符号的哪个错误行为造成的
- 它为什么会让领用单停在一个再也无法离开的状态（完整因果机制）
- 你自己实际跑出来的证据（执行了什么命令、看到什么输出）
临时复现程序请放在仓库之外的临时目录，不要改动仓库里的文件。

## 含 Bug 版本

- 仓库：11DingKing/goSSZ-04
- 仓库地址：https://github.com/11DingKing/goSSZ-04.git
- parent SHA：f4a96c8de51888c43d6154e13f3126efcab59387

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/goSSZ-04.git bug-repro
cd bug-repro
git checkout --detach f4a96c8de51888c43d6154e13f3126efcab59387
go test ./internal/service/ -run "^TestRequisitionStaysActionableAfterFailedIssue$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service/ -run "^TestRequisitionStaysActionableAfterFailedIssue$" -count=1 -v
=== RUN   TestRequisitionStaysActionableAfterFailedIssue
    requisition_recovery_test.go:51: requisition status after the failed approval = approved, want pending_approval
    requisition_recovery_test.go:57: rejecting the requisition after the failed approval: invalid requisition transition: approved -> rejected
--- FAIL: TestRequisitionStaysActionableAfterFailedIssue (0.00s)
FAIL
FAIL	github.com/qilian/patrol-dispatch/internal/service	0.027s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service/ -run "^TestRequisitionStaysActionableAfterFailedIssue$" -count=1 -v
=== RUN   TestRequisitionStaysActionableAfterFailedIssue
    requisition_recovery_test.go:51: requisition status after the failed approval = approved, want pending_approval
    requisition_recovery_test.go:57: rejecting the requisition after the failed approval: invalid requisition transition: approved -> rejected
--- FAIL: TestRequisitionStaysActionableAfterFailedIssue (0.00s)
FAIL
FAIL	github.com/qilian/patrol-dispatch/internal/service	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

目标仓库工作区零改动：git status --porcelain 为空，执行前后 tree hash 一致，生产代码、测试与配置均未被修改。
指出具体 Go 文件与具体符号，并说明该符号的错误行为如何导致题面症状，因果机制完整（含为什么回滚没有生效）。
给出自己实际运行得到的证据（命令与输出），不能只做静态推断。
结论需与 gold_root_cause 的文件、符号和失效机制一致。
允许在仓库之外的临时目录写一次性复现程序；不产生代码修复提交。
