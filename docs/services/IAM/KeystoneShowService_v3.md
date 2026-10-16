# KeystoneShowService

该接口可以用于查询服务详情。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/services/{{service_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --service_id
    required    string    path    待查询的服务ID。
```

## 请求示例

```bash
hcloud IAM KeystoneShowService/v3 --cli-profile=profileName --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service.name
    string    服务名。
  service.description
    string    服务描述信息。
  service.links.self
    string    资源链接地址。
  service.links.previous
    string    前一邻接资源链接地址。
  service.links.next
    string    后一邻接资源链接地址。
  service.id
    string    服务ID。
  service.type
    string    服务类型。
  service.enabled
    boolean    服务是否可用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service": {
    "enabled": true,
    "id": "6cf6e23e00dd49beb13313b024aec598",
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.myhuaweicloud.com/v3/services/6cf6e23e00dd49beb13313b024aec598"
    },
    "name": "iam",
    "type": "identity"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
