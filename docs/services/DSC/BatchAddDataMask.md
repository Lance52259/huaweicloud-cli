# BatchAddDataMask

对数据进行脱敏

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/data/mask`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data.[N].{*}
    required    object    body    待脱敏的数据
  --mask_strategies.[N].algorithm
    required    string    body    脱敏算法名称，详情见附录"动态脱敏策略配置"。
  --mask_strategies.[N].name
    required    string    body    需要脱敏的字段名称，最大支持长度256。
  --mask_strategies.[N].parameters.{*}
    optional    object    body    脱敏算法参数，详情见附录"动态脱敏策略配置"。
```

## 请求示例

1. 执行 `hcloud DSC BatchAddDataMask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC BatchAddDataMask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": [
      {
        "{*}": "value"
      }
    ],
    "mask_strategies": [
      {
        "algorithm": "value",
        "name": "value",
        "parameters": {
          "{*}": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC BatchAddDataMask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  masked_data.[N].{*}
    object    脱敏后的数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "masked_data": [
    {
      "col": "target"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DSC.00000004",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
