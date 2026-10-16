# ShowUserDisclaimer

查询租户签署免责条款详情

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/user-disclaimer-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --fields.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ShowUserDisclaimer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ShowUserDisclaimer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ShowUserDisclaimer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "b87e849d1b10a414d57b12bf427f8570",
  "user_disclaimer_record": {
    "created_at": "2023-06-05T09:37:19Z",
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "updated_at": "2023-06-05T09:37:19Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
