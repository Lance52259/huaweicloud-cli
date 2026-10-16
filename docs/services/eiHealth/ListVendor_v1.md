# ListVendor

获取供应商列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vendors`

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
hcloud eiHealth ListVendor/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    供应商个数
  vendors.[N].id
    string    供应商id
  vendors.[N].domain_id
    string    账号id
  vendors.[N].name
    string    名称
  vendors.[N].logo
    string    logo图片base64编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vendors": [
    {
      "domain_id": "09e517572000d42f0ffbc00161363380",
      "id": "09e517572000d42f0ffbc00161366480",
      "logo": "data:image/png;base64,iVBOxxxxx",
      "name": "test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
