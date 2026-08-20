# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

新增校准操作员时，审计因为操作者引用无效而失败，接口虽然报错，人员列表里却已经出现新记录，再次登记就提示冲突。先不要修改目标仓库代码。请实际复现并比较失败前后的数据库行，沿调用链说明为何人员数据没有随审计回滚；调查期间生产代码、测试和配置必须保持不变。

## 含 Bug 版本

- 仓库：vance1028/photonforge-19
- 仓库地址：https://github.com/vance1028/photonforge-19.git
- parent SHA：ec5b57268f662c7d028821d87f88e8ab13c2a83f

## 复现步骤

```bash
git clone -- https://github.com/vance1028/photonforge-19.git bug-repro
cd bug-repro
git checkout --detach ec5b57268f662c7d028821d87f88e8ab13c2a83f
go test ./internal/service -run "^TestCalibrationOperatorRegistrationRollsBackWhenAuditFails$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestCalibrationOperatorRegistrationRollsBackWhenAuditFails$" -count=1 -v
=== RUN   TestCalibrationOperatorRegistrationRollsBackWhenAuditFails
    calibration_operator_transaction_contract_test.go:52: persisted calibration_operators=1
--- FAIL: TestCalibrationOperatorRegistrationRollsBackWhenAuditFails (0.00s)
FAIL
FAIL	photonforge-calibration/internal/service	0.002s
FAIL

```

stderr：

```text
warning: internal/service/calibration_operator_transaction_contract_test.go has type 100755, expected 100644
warning: internal/service/calibration_operator_transaction_contract_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestCalibrationOperatorRegistrationRollsBackWhenAuditFails$" -count=1 -v
=== RUN   TestCalibrationOperatorRegistrationRollsBackWhenAuditFails
    calibration_operator_transaction_contract_test.go:52: persisted calibration_operators=1
--- FAIL: TestCalibrationOperatorRegistrationRollsBackWhenAuditFails (0.01s)
FAIL
FAIL	photonforge-calibration/internal/service	0.169s
FAIL

```

stderr：

```text
warning: internal/service/calibration_operator_transaction_contract_test.go has type 100755, expected 100644
warning: internal/service/calibration_operator_transaction_contract_test.go has type 100755, expected 100644

```

## 通过条件

准确定位唯一根因，说明错误行为如何沿实际调用链造成题面症状，并提供可复核的运行、代码和数据库或并发时序证据；目标仓库生产代码、测试和配置零改动。
准确结论必须匹配预先冻结的文件、符号、错误行为和完整因果机制。
