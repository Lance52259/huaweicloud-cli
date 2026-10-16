# GetAvailableZone

根据指定ID查询资源池下的可用分区详情。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcserviceaccess/available-zones/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --id
    required    string    path    Available zone ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS GetAvailableZone --cli-profile=profileName --id=value --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "az_id": "3B2796AB138C3F818902A7755E438382",
  "clusters": [
    {
      "fc_id": "urn:sites:516F0A5E:clusters:364",
      "hypervisorType": "kvm",
      "id": "7D0DCF788D4E359CBA664209FD76E451",
      "name": "CNACluster2",
      "osVendor": "euler"
    }
  ],
  "name": "AZ01",
  "status": "normal",
  "type": "FC"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
