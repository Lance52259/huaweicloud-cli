# ShowPublicIpType

查询PublicIp类型

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/publicip_types`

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
hcloud EIP ShowPublicIpType/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicip_types": [
    {
      "id": "143fe300-78bc-4e2b-ae4b-d7a2ae7f2197",
      "type": "5_bgp"
    },
    {
      "id": "71d56cb8-e86e-403b-8ace-8551ff075986",
      "type": "5_test"
    },
    {
      "id": "985579ea-be40-409e-82b0-68d8acc10865",
      "type": "5_union"
    },
    {
      "id": "caaef6af-6662-45b0-bd55-519673265a42",
      "type": "5_telcom"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
