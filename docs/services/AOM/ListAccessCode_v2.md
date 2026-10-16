# ListAccessCode

该接口用于获取Prometheus实例调用凭证。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/access-code`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud AOM ListAccessCode/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_codes.[N].access_code
    string    access_code。
  access_codes.[N].access_code_id
    string    access_code_id。
  access_codes.[N].create_at
    integer    创建时间。
  access_codes.[N].status
    string    状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_codes": [
    {
      "access_code": "b***OOJpV***B4ciU*******NfR2f9xZ******tgpba******yQS66Ih****a",
      "access_code_id": "c6*04****ee6e******092*****45**3",
      "create_at": 1700796457506243016,
      "status": "enable"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
