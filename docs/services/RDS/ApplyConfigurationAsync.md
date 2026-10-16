# ApplyConfigurationAsync

应用参数模板。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3.1/{{project_id}}/configurations/{{config_id}}/apply`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --config_id
    required    string    path    参数模板ID。
  --instance_ids.[N]
    required    array<string>    body    实例ID列表。
```

## 请求示例

1. 执行 `hcloud RDS ApplyConfigurationAsync --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ApplyConfigurationAsync --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ApplyConfigurationAsync --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apply_results": [
    {
      "instance_id": "fe5f5a07539c431181fc78220713aebein01",
      "instance_name": "zyy1",
      "restart_required": false,
      "success": true
    },
    {
      "instance_id": "73ea2bf70c73497f89ee0ad4ee008aa2in01",
      "instance_name": "zyy2",
      "restart_required": false,
      "success": true
    }
  ],
  "configuration_id": "cf49bbd7d2384878bc3808733c9e9d8bpr01",
  "configuration_name": "paramsGroup-bcf9",
  "success": true
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
