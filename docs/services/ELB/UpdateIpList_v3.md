# UpdateIpList

添加新的IP地址到IP地址组的IP列表中，或更新已有IP地址的描述。不支持通过该接口删除ip_list中已有的IP地址。
注意：
- 0.0.0.0与0.0.0.0/32视为重复，0:0:0:0:0:0:0:1与::1与::1/128视为重复，只会保存其中一个。
- 更新IP地址组中的ip_list会影响所有已关联的监听器，请谨慎操作。

[荷兰region不支持该API](tag:dt)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/ipgroups/{{ipgroup_id}}/iplist/create-or-update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ipgroup_id
    required    string    path    **参数解释**：IP地址组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ipgroup.description
    optional    string    body    **参数解释**：备注信息。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为0-255个字符。
    
    **默认取值**：不涉及
  --ipgroup.ip_list.[N].description
    optional    string    body    **参数解释**：备注信息。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为0-255个字符。
    
    **默认取值**：不涉及
  --ipgroup.ip_list.[N].ip
    optional    string    body    **参数解释**：IP地址组中的IP信息。
    
    **约束限制**：不涉及
    
    **取值范围**：支持IPv4和IPv6地址类型，格式为IP地址、IP地址段或IP地址范围，IP地址范围格式为ip-ip，例如192.168.1.2-192.168.2.253或者2001:0DB8:02de::0e12-2001:0DB8:02de::0e13，终止IP需要大于起始IP。
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  --ipgroup.name
    optional    string    body    **参数解释**：IP地址组的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB UpdateIpList/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateIpList/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ipgroup": {
      "description": "value",
      "ip_list": [
        {
          "description": "value",
          "ip": "value"
        }
      ],
      "name": "value"
    }
  },
  "path": {
    "ipgroup_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB UpdateIpList/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ipgroup.id
    string    **参数解释**：IP地址组的ID。
    
    **取值范围**：不涉及
  ipgroup.name
    string    **参数解释**：IP地址组的名称。
    
    **取值范围**：不涉及
  ipgroup.description
    string    **参数解释**：IP地址组的描述信息。
    
    **取值范围**：不涉及
  ipgroup.ip_list.[N].ip
    string    **参数解释**：IP地址组中的IP地址。
    
    **取值范围**：IP地址段格式为ip-ip，例如192.168.1.2-192.168.2.253或者2001:0DB8:02de::0e12-2001:0DB8:02de::0e13，终止IP需要大于起始IP。
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  ipgroup.ip_list.[N].description
    string    **参数解释**：IP地址组中ip的备注信息。
    
    **取值范围**：长度为0-255个字符。
  ipgroup.listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  ipgroup.project_id
    string    **参数解释**：IP地址组的项目ID。
    
    **取值范围**：不涉及
  ipgroup.enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  ipgroup.created_at
    string    **参数解释**：IP地址组的创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  ipgroup.updated_at
    string    **参数解释**：IP地址组的更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ipgroup": {
    "created_at": "2021-11-29T10:40:30Z",
    "description": "",
    "enterprise_project_id": "0",
    "id": "353d6c3b-aca0-40b7-a059-fad8b20419e7",
    "ip_list": [
      {
        "description": "test update ip0",
        "ip": "192.168.1.120"
      },
      {
        "description": "test update ip2",
        "ip": "192.168.1.122"
      },
      {
        "description": "test",
        "ip": "192.168.1.123"
      }
    ],
    "listeners": [
      {
        "id": "acef0c4d-3bd5-4cd0-8d83-c53e5b1fd652"
      },
      {
        "id": "edb23879-5511-4412-8b7b-9574de7a1295"
      }
    ],
    "name": "test_ipg",
    "project_id": "060576798a80d5762fafc01a9b5eedc7",
    "updated_at": "2022-12-05T13:14:01Z"
  },
  "request_id": "46d0dcbec23987f1429491731dce0feb"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
