# ListDatastoresDetails

查询引擎列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/datastores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListDatastoresDetails --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastores.[N].supported_versions.[N]
    array<string>    部署形态支持的引擎版本列表
  datastores.[N].instance_mode
    string    部署形态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datastores": [
    {
      "instance_mode": "independent",
      "supported_versions": [
        "V2.0-2.0",
        "V2.0-2.3",
        "V2.0-2.6",
        "V2.0-2.9"
      ]
    },
    {
      "instance_mode": "ha",
      "supported_versions": [
        "V2.0-2.0",
        "V2.0-2.3",
        "V2.0-2.6",
        "V2.0-2.9"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
