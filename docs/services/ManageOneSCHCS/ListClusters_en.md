# ListClusters

Query the cluster list.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcserviceaccess/clusters`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --cloud_infra_id
    required    string    query    Indicates the resource pool ID.
  --type
    optional    string    query    Indicates the cluster querying mode.
```

## Examples

```bash
hcloud ManageOneSCHCS ListClusters --cli-profile=profileName --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

No built-in error code data for this service.
