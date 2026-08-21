# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

海关接口偶发变慢时，第一次提交会在很短的单次时限后返回临时错误；平台配置了继续重试，整笔请求的总时限也还没到，但后续尝试没有真正抵达网关，最终直接报 deadline exceeded。请先不要修改代码，查清每次尝试使用的上下文为何在第一次超时后全部失效，并用网关调用次数和整体上下文状态证明这条链路。

## 含 Bug 版本

- 仓库：VanceMichael/go-label-canalclear-g01-r03
- 仓库地址：https://github.com/VanceMichael/go-label-canalclear-g01-r03.git
- parent SHA：2d2c360309a53f197d16cc498052d375852352e6

## 复现步骤

```bash
git clone -- https://github.com/VanceMichael/go-label-canalclear-g01-r03.git bug-repro
cd bug-repro
git checkout --detach 2d2c360309a53f197d16cc498052d375852352e6
go test ./internal/customs -run ^TestCustomsSubmissionRetriesWithinOverallDeadline$ -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/customs -run ^TestCustomsSubmissionRetriesWithinOverallDeadline$ -count=1
--- FAIL: TestCustomsSubmissionRetriesWithinOverallDeadline (0.04s)
    attempt_budget_test.go:42: decision={Reference: Status: Reason: DecidedAt:0001-01-01 00:00:00 +0000 UTC} err=customs submission failed: context deadline exceeded
FAIL
FAIL	github.com/VanceMichael/go-base-canalclear-g01/internal/customs	0.077s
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
$ go test ./internal/customs -run ^TestCustomsSubmissionRetriesWithinOverallDeadline$ -count=1
--- FAIL: TestCustomsSubmissionRetriesWithinOverallDeadline (0.03s)
    attempt_budget_test.go:42: decision={Reference: Status: Reason: DecidedAt:0001-01-01 00:00:00 +0000 UTC} err=customs submission failed: context deadline exceeded
FAIL
FAIL	github.com/VanceMichael/go-base-canalclear-g01/internal/customs	0.034s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

根因结论必须准确定位 attempt context 在重试循环外只创建一次的失效机制，说明第一次单次 deadline 如何永久取消它、HTTPClient.Submit 如何在后续迭代入口短路，以及为何整体请求仍有效却只发生一次真实网关调用。证据应复现 TestCustomsSubmissionRetriesWithinOverallDeadline，核对目标为两次网关尝试而当前得到提前的 deadline 错误；目标仓库代码、测试和配置零改动。
