# ListClusters

查询集群列表信息。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcserviceaccess/clusters`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    query    资源池ID。
  --type
    optional    string    query    查询集群方式。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListClusters --cli-profile=profileName --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusters": [
    {
      "hypervisorType": "kvm",
      "name": "TestCluster02",
      "nativeId": "urn:sites:40FE076F:clusters:321",
      "osVendor": "euler",
      "ownerId": "5F18367E1EC038B482E508961CDDFD61",
      "podId": "5D1AD70B90663D12BD0B286441D20B68",
      "regionId": "C4CA4238A0B933828DCC509A6F75849B",
      "remark": "",
      "resId": "FC07C26C823D3BA3A65101FCD80DE027",
      "resourcePoolId": "939E3FA953DB3598A002252E308DF3F9",
      "resourcePoolName": "FC_fc-bj-1_"
    },
    {
      "hypervisorType": "kvm",
      "name": "TestCluster01",
      "nativeId": "urn:sites:40FE076F:clusters:376",
      "osVendor": "euler",
      "ownerId": "5F18367E1EC038B482E508961CDDFD61",
      "podId": "5D1AD70B90663D12BD0B286441D20B68",
      "regionId": "C4CA4238A0B933828DCC509A6F75849B",
      "remark": "",
      "resId": "31D796DE99DA3D9FBA0871BF7120F997",
      "resourcePoolId": "939E3FA953DB3598A002252E308DF3F9",
      "resourcePoolName": "FC_fc-bj-1"
    },
    {
      "hypervisorType": "kvm",
      "name": "TestCluster",
      "nativeId": "urn:sites:40FE076F:clusters:266",
      "osVendor": "euler",
      "ownerId": "5F18367E1EC038B482E508961CDDFD61",
      "podId": "5D1AD70B90663D12BD0B286441D20B68",
      "regionId": "C4CA4238A0B933828DCC509A6F75849B",
      "remark": "there is no resource assicoted whit",
      "resId": "E6357220B8543869AD3865B5E604530F",
      "resourcePoolId": "939E3FA953DB3598A002252E308DF3F9",
      "resourcePoolName": "FC_fc-bj-1_"
    }
  ],
  "total": 3
}
```

## 常见错误码

该云服务暂无内置错误码数据。
