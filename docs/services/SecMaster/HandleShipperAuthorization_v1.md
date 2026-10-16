# HandleShipperAuthorization

授权处理

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/authorizations/handle`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --ids.[N]
    required    array<string>    body    数据 ID
  --type
    required    integer    body    0-同意 2-拒绝 3-取消
```

## 请求示例

1. 执行 `hcloud SecMaster HandleShipperAuthorization/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster HandleShipperAuthorization/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ],
    "type": 1
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster HandleShipperAuthorization/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    错误码，0表示成功，其他值表示错误
  msg
    string    返回的状态信息，用于描述当前请求的结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "msg": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
