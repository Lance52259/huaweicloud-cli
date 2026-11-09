# ChangeDeadLockSwitchNew

修改死锁开关

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dead-lock/switch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    body    数据库引擎类型，取值范围：mysql
  --instance_id
    required    string    body    实例ID，实例的唯一标识
  --retention_hours
    required    integer    body    保存时长
  --switch_on
    required    boolean    body    开关状态，取值范围：false（关闭）、true（开启）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ChangeDeadLockSwitchNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ChangeDeadLockSwitchNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "engine_type": "mysql",
    "instance_id": "12345",
    "retention_hours": 168,
    "switch_on": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ChangeDeadLockSwitchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  status
    integer    状态值。取值范围：1（成功）、2（失败无需轮询）、3（失败需要轮询）
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
