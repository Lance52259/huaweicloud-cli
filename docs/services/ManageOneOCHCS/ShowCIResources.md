# ShowCIResources

该接口提供分页查询租户资源的能力，并支持根据条件的增量查询。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/tenant/resources/{{class-name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --class-name
    required    string    path    资源类型，和《资源北向模型》中的资源类型与视图类型保持一致。
  --condition
    optional    string    query    增量查询条件，格式示例： last_Modified+%3e%3d+timeStamp1+%26+last_Modified+%3c+timeStamp2，为last_Modified ≥ timeStamp1 & last_Modified < timeStamp2编码后的内容。
    其中：
      * last_Modified为资源变更时间，通过该字段实现增量查询；
      * timeStamp1和timeStamp2为last_Modified查询条件的值，单位为毫秒。
  --limit
    optional    integer    query    查询数据数目上限，如果不配置取默认值100。
  --offset
    optional    integer    query    偏移量。偏移量的值必须能被limit整除。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowCIResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowCIResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "class-name": "value"
  },
  "query": {
    "condition": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ShowCIResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currentPage": 1,
  "objList": [
    {
      "fixedIpAddress": "127.0.0.1",
      "floatingIpAddress": "127.0.0.1",
      "id": 3182629408092289,
      "last_Modified": 1478927053253,
      "nativeId": "floatingip_419",
      "networkId": 1498198737218387000,
      "ownerId": 5318291468231165000,
      "portId": 8649569718647558,
      "projectId": "tenant_300_84",
      "regionId": 1,
      "regionName": "Global",
      "resId": 5124422638412484000,
      "routerId": 8894869722586954000,
      "status": "ACTIVE",
      "unuseTime": "",
      "useTime": "2016-11-12T10:30:13"
    }
  ],
  "pageSize": 1,
  "totalNum": 88,
  "totalPageNo": 88
}
```

## 常见错误码

该云服务暂无内置错误码数据。
