# BatchAddDataMask

对数据进行脱敏

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/data/mask`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DSC BatchAddDataMask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC BatchAddDataMask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
        "algorithm": "SHA256",
        "name": "string",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DSC BatchAddDataMask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
