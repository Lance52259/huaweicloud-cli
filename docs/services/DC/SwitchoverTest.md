# SwitchoverTest

客户双专线接入，需要支持双线自动倒换，方便进行功能测试。 虚拟接口进行倒换测试会导致接口关闭，业务流量中断。 对于虚拟接口，支持“关闭接口”和“开放接口”两种操作。 1、关闭接口：下发shutdown命令，关闭接口； 2、开放接口：下发undo_shutdown命令，使能接口。 倒换测试选择shutdown时，虚拟接口的状态为ADMIN_SHUTDOWN，此状态不允许虚拟接口的其他操作。 倒换测试选择undo_shutdown时，虚拟接口的状态为ACTIVE。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/switchover-test`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --switchover_test_record.operation
    optional    string    body    shutdown, undo_shutdown表示倒换测试操作类型
  --switchover_test_record.resource_id
    optional    string    body    倒换测试的资源对象ID
  --switchover_test_record.resource_type
    optional    string    body    倒换测试的资源对象类型
```

## 请求示例

```bash
hcloud DC SwitchoverTest --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    操作请求ID
  switchover_test_record.id
    string    倒换测试记录的唯一标识
  switchover_test_record.tenant_id
    string    租户ID
  switchover_test_record.resource_id
    string    倒换测试的资源对象ID
  switchover_test_record.resource_type
    string    倒换测试的资源对象类型
  switchover_test_record.operation
    string    shutdown, undo_shutdown表示倒换测试操作类型
  switchover_test_record.start_time
    string    倒换测试操作的开始时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  switchover_test_record.end_time
    string    倒换测试操作的结束时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  switchover_test_record.operate_status
    string    倒换测试状态记录
    STARTING: 初始状态
    INPROGRESS: 配置下发中
    COMPLETE: 配置下发完成
    ERROR: 配置下发失败
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "f91634a12b116b6f946d7871f5b4de18",
  "switchover_test_record": {
    "end_time": "2023-10-09T18:41:23.000Z",
    "id": "862d61f1-d9ea-4093-ba0e-2b8d415e3ab3",
    "operate_status": "STARTING",
    "operation": "shutdown",
    "resource_id": "d0b3329c-0063-470c-b1dc-657656b2e540",
    "resource_type": "virtual_interface",
    "start_time": "2023-10-09T18:41:23.000Z",
    "tenant_id": "de58f033eb664102ba85e4a5db473ca5"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
