# CreateServiceAgency

根据body体中的角色和作用范围，创建委托，并将策略赋予给委托

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/agency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --organizations.[N].account_id
    optional    string    body    角色id
  --organizations.[N].organization_id
    optional    string    body    角色id
  --role_descriptions.[N].description
    optional    string    body    描述
  --role_descriptions.[N].display_name
    optional    string    body    角色名称
  --role_descriptions.[N].id
    optional    string    body    角色id
  --role_descriptions.[N].role_description
    optional    string    body    角色描述
  --role_descriptions.[N].scope
    optional    string    body    角色范围
```

## 请求示例

1. 执行 `hcloud SecMaster CreateServiceAgency/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateServiceAgency/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "organizations": [
      {
        "account_id": "value",
        "organization_id": "value"
      }
    ],
    "role_descriptions": [
      {
        "description": "value",
        "display_name": "value",
        "id": "value",
        "role_description": "value",
        "scope": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateServiceAgency/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "csb.00180005",
  "error_msg": "Do not have the permission to create agency details. Ask the administrator to add the iam:agencies:createAgency permission."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "csb.00180001",
  "error_msg": "The system is busy. Please try again later."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
