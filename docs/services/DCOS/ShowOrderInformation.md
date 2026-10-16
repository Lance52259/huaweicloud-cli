# ShowOrderInformation

获取服务服务单项目信息

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`GET /v1/orders/information/{{model_code}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --model_code
    required    string    path    服务单类型编码
```

## 请求示例

```bash
hcloud DCOS ShowOrderInformation --cli-profile=profileName --model_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  phone.[N].id
    string    唯一标识
  phone.[N].country_code
    string    国家码
  phone.[N].phone
    string    电话号码
  phone.[N].default_option
    boolean    是否默认
  sop.[N].file_cn_name
    string    中文版本文件名称
  sop.[N].file_cn_id
    string    中文版本文件id
  sop.[N].file_en_name
    string    英文版本文件名称
  sop.[N].file_en_id
    string    英文版本文件id
  sop.[N].ownership
    string    归属组织
  sop.[N].default_options
    boolean    是否默认
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "phone": "+86-18888888888",
  "sop": [
    {
      "default_options": true,
      "file_cn_id": "454354",
      "file_cn_name": "下电SOP.txt",
      "file_en_id": "string",
      "file_en_name": "string",
      "ownership": "hw"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
