# ListCloudServiceNodes

查询云服务节点及监控配置

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/mosmservice/v1/services/{{serviceId}}/node-monitors`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --serviceId
    required    string    path    服务id,通过调用“查询云服务”接口获取
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListCloudServiceNodes --cli-profile=profileName --serviceId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node-monitors": [
    {
      "hostIp": "192.168.26.62",
      "logConfig": "mo_logconfig",
      "macros": [
        {
          "macro": "HOST_IP",
          "value": "192.168.26.62"
        }
      ],
      "monitorTemplateId": "cloud_sop_redis_template"
    },
    {
      "hostIp": "192.168.26.64",
      "logConfig": "mo_logconfig",
      "monitorTemplateId": "cloud_sop_service_template"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
