# CreateResizeOrder

包周期实例变更规格

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/orders/instances/{{instance_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --auto_open_security_group_rule
    optional    boolean    body    自动开启安全组规则
  --execute_immediately
    optional    boolean    body    启动迅速
  --new_capacity
    optional    number    body    新的容量，单位是GB
  --password
    optional    string    body    密码
  --spec_code
    optional    string    body    区域代码
```

## 请求示例

1. 执行 `hcloud DCS CreateResizeOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateResizeOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_open_security_group_rule": true,
    "execute_immediately": true,
    "new_capacity": 1,
    "password": "value",
    "spec_code": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS CreateResizeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID，仅在创建包周期实例时返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2306141625TRHE4"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
