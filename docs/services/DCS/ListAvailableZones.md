# ListAvailableZones

查询所在局点的可用区信息

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/available-zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud DCS ListAvailableZones --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_id
    string    区域ID。
  available_zones.[N].code
    string    可用区编码。
  available_zones.[N].port
    string    可用区端口号。
  available_zones.[N].name
    string    可用区名称。
  available_zones.[N].id
    string    可用区ID。
  available_zones.[N].resource_availability
    string    分区上是否还有可用资源。
    - true：还有资源。
    - false：资源已售罄。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zones": [
    {
      "code": "cn-north-4a",
      "id": "effdcbc7d4d64a02aa1fa26b42f56533",
      "name": "可用区1",
      "port": "8403",
      "resource_availability": "true"
    },
    {
      "code": "cn-north-4b",
      "id": "a0865121f83b41cbafce65930a22a6e8",
      "name": "可用区2",
      "port": "8404",
      "resource_availability": "true"
    },
    {
      "code": "cn-north-4c",
      "id": "2dcb154ac2724a6d92e9bcc859657c1e",
      "name": "可用区3",
      "port": "8408",
      "resource_availability": "true"
    }
  ],
  "region_id": "cn-north-4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
