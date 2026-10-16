# ListResourcesOfResourceView

查询CMDB跨账号资源视图聚合的资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/resource/views/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    **参数解释：**
    用于分页查询，查询数量，最大的返回数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，在1-500范围。
    **默认取值：**
    不涉及。
  --view_id
    required    string    query    **参数解释：**
    视图ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义生成 长度1~32之间。
    **默认取值：**
    不涉及。
  --offset
    optional    string    query    **参数解释：**
    用于分页查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
    **默认取值：**
    不涉及。
  --provider
    optional    string    query    **参数解释：**
    云服务名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，可选esc，cce等资源。
    **默认取值：**
    不涉及。
  --type
    optional    string    query    **参数解释：**
    资源类型名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，云资源类型。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC ListResourcesOfResourceView --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListResourcesOfResourceView --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": "value",
    "provider": "value",
    "type": "value",
    "view_id": "value"
  }
}
```

```bash
hcloud COC ListResourcesOfResourceView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    id。
    **取值范围：**
    不涉及。
  data.[N].view_id
    string    **参数解释：**
    视图id。
    **取值范围：**
    不涉及。
  data.[N].rms_resource_id
    string    **参数解释：**
    对应rms_resource集合中的id值。
    **取值范围：**
    不涉及。
  data.[N].resource_id
    string    **参数解释：**
    资源id。。
    **取值范围：**
    跨账号资源下且视图管理下对应的资源id。
  data.[N].domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    用户登录租户对应的账号ID。
  data.[N].name
    string    **参数解释：**
    资源名称。
    **取值范围：**
    视图下的资源名称。
  data.[N].ep_id
    string    **参数解释：**
    企业项目ID。
    **取值范围：**
    请选择[[企业管理](https://support.huaweicloud.com/usermanual-em/em_eps_qs_0400.html)](tag:hws)[[企业管理](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/em_eps_qs_0400.html)](tag:hws_hk)中存在的项目ID。。
  data.[N].ep_name
    string    **参数解释：**
    企业项目名称。
    **取值范围：**
    不涉及。
  data.[N].project_id
    string    **参数解释：**
    Openstack中的项目ID。
    **取值范围：**
    不涉及。
  data.[N].provider
    string    **参数解释：**
    云服务名称。
    **取值范围：**
    不涉及。
  data.[N].type
    string    **参数解释：**
    资源类型。
    **取值范围：**
    不涉及。
  data.[N].region_id
    string    **参数解释：**
    区域id。
    **取值范围：**
    不涉及。
  data.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    不涉及。
  data.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    不涉及。
  data.[N].properties
    object    **参数解释：**
    存储资源的附加字段信息，通常用于展示、筛选等。
    **取值范围：**
    不涉及。
  data.[N].ingest_properties
    object    **参数解释：**
    数据采集属性,描述视图系统采集该资源时所记录的附加信息。
    **取值范围：**
    不涉及。
  data.[N].agent_id
    string    **参数解释：**
    uniagent的id值。
    **取值范围：**
    不涉及。
  data.[N].agent_state
    string    **参数解释：**
    uniagent的状态。
    **取值范围：**
    不涉及。
  data.[N].inner_ip
    string    **参数解释：**
    资源内网ip。
    **取值范围：**
    不涉及。
  data.[N].associated_group_list
    object    **参数解释：**
    绑定的资源组信息列表。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "agent_id": null,
      "agent_state": null,
      "associated_group_list": null,
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "ep_id": "9d414beb-88b7-4ea8-9e61-1ebb64876849",
      "ep_name": "COC",
      "id": "674034ed9de91350a4753232",
      "ingest_properties": null,
      "inner_ip": null,
      "name": "runbook-test-0088ab2误删",
      "project_id": "10a6c23c2a1044779794798beb067c94",
      "properties": {
        "ExtVolumesAttached": [
          {
            "bootIndex": "0",
            "device": "/dev/vda",
            "id": "f85d484e-f502-43e2-9f99-3add086884ef"
          }
        ],
        "OsDcfDiskConfig": "MANUAL",
        "OsExtAz": "cn-north-7c",
        "OsExtStsPowerState": 4,
        "OsExtStsVmState": "stopped",
        "OsSrvUsgLaunchedAt": "2023-06-27T08:35:10.000000",
        "accessIpv4": "",
        "accessIpv6": "",
        "addresses": [
          {
            "OsExtIpsMacAddr": "fa:16:3e:f0:48:a6",
            "OsExtIpsPortId": "1f653e40-423d-4df0-b539-16c3cfd2a2bd",
            "OsExtIpsType": "fixed",
            "addr": "192.168.0.94",
            "primary": true,
            "version": 4
          }
        ],
        "configDrive": "",
        "flavor": {
          "disk": "0",
          "id": "s6.small.1",
          "name": "s6.small.1",
          "ram": "1024",
          "vcpus": "1"
        },
        "hostId": "387bf199de0b370202251e0db98291285b8b5849b5df74bec036abae",
        "hostName": "runbook-test-0088",
        "hostStatus": "UP",
        "locked": false,
        "metadata": {
          "chargingMode": "0",
          "ecmResStatus": "",
          "imageName": "Public-CAD-HCE-BaseTemplate-2.0.2312.1-x86_64-Standard",
          "meteringImageId": "5086e876-a5c2-4d45-a734-1e0c0f664730",
          "meteringImageType": "gold",
          "meteringResourcesPerCode": "s6.small.1.linux",
          "osBit": "64",
          "osType": "Linux",
          "vpcId": "44cec12a-3d51-4101-962e-c973fc4ea948"
        },
        "osextsrvattr": {
          "host": "dd9e17d37e277347b5c29e6ee04c9f5e2aafe6e4a84596c541c48179",
          "hostName": "runbook-test-0088",
          "hypervisorHostName": "c3a03e89b2504db22be4a695b862662205800ca4ac466a8f8d177e60",
          "instanceName": "instance-008def4e",
          "kernelId": "",
          "launchIndex": 0,
          "ramdiskId": "",
          "reservationId": "r-lljtv8ct",
          "rootDeviceName": "/dev/vda"
        },
        "schedulerHints": {},
        "securityGroup": [
          {
            "id": "9e262f72-2f9a-4534-8a56-412710913895",
            "name": "default"
          }
        ],
        "status": "SHUTOFF",
        "userId": "9fec03ee5b1040818b91bef6e16213df"
      },
      "provider": "ecs",
      "region_id": "cn-north-7",
      "resource_id": "0228b9bb-7567-49ca-9707-4d851a863ec4",
      "rms_resource_id": "6569f4f04552f23e97babff3",
      "tags": [
        {
          "key": "FASA",
          "value": "gdsa"
        },
        {
          "key": "ID3",
          "value": "123456789"
        },
        {
          "key": "ID",
          "value": "123456789"
        },
        {
          "key": "43243",
          "value": "45RT"
        },
        {
          "key": "ID2",
          "value": "123456789"
        }
      ],
      "type": "cloudservers",
      "view_id": "674034ec9de91350a4753230"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
