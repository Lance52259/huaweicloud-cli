# CreateIpGroup

创建IP地址组。IP地址组用于关联监听器，设置监听器访问控制，指定可以访问或者禁止访问监听器的IP地址。
支持IPv4和IPv6类型地址，可以设置单个IP地址、IP地址段和连续IP地址范围。IP地址范围的格式为ip-ip，例如10.12.3.1-10.12.3.10。

注意：0.0.0.0与0.0.0.0/32视为重复，0:0:0:0:0:0:0:1与::1与::1/128视为重复，只会保存其中一个。

[荷兰region不支持IP地址组功能，请勿使用。](tag:dt)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/ipgroups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ipgroup.ip_list.[N].ip
    required    string    body    **参数解释**：IP地址组中的IP信息。
    
    **约束限制**：不涉及
    
    **取值范围**：支持IPv4和IPv6地址类型，格式为单个IP地址、IP地址段或连续IP地址范围，IP地址范围格式为ip-ip，例如192.168.1.2-192.168.2.253或者2001:0DB8:02de::0e12-2001:0DB8:02de::0e13，终止IP需要大于起始IP。
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  --ipgroup.description
    optional    string    body    **参数解释**：IP地址组的描述。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为0-255个字符。
    
    **默认取值**：不涉及
  --ipgroup.enterprise_project_id
    optional    string    body    **参数解释**：资源所属的企业项目ID。创建时不传则资源属于default企业项目，返回enterprise_project_id="0"。
    
    **约束限制**：不能传入空字符串""或不存在的企业项目ID。
    
    **取值范围**：不涉及
    
    **默认取值**："0"
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --ipgroup.ip_list.[N].description
    optional    string    body    **参数解释**：备注信息。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为0-255个字符。
    
    **默认取值**：不涉及
  --ipgroup.name
    optional    string    body    **参数解释**：IP地址组的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为0-255个字符。
    
    **默认取值**：不涉及
  --ipgroup.project_id
    optional    string    body    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
    
    **默认取值**：不涉及
    
    > 该字段实际无效，最终使用url中的project_id。
```

## 请求示例

1. 执行 `hcloud ELB CreateIpGroup/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateIpGroup/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ipgroup": {
      "description": "value",
      "enterprise_project_id": "value",
      "ip_list": [
        {
          "description": "value",
          "ip": "value"
        }
      ],
      "name": "value",
      "project_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateIpGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "ipgroup": {
    "created_at": "2018-01-16T03:19:16Z",
    "description": "",
    "enterprise_project_id": "0",
    "id": "8722e0e0-9cc9-4490-9660-8c9a5732fbb0",
    "ip_list": [
      {
        "description": "",
        "ip": "192.168.1.123"
      },
      {
        "description": "test_ip",
        "ip": "192.168.3.0/24"
      }
    ],
    "listeners": [
      {
        "id": "88f9c079-29cb-435a-b98f-0c5c0b90c2bd"
      },
      {
        "id": "2f4c9644-d5d2-4cf8-a3c0-944239a4f58c"
      }
    ],
    "name": "test_ipg",
    "project_id": "45977fa2dbd7482098dd68d0d8970117",
    "updated_at": "2018-01-16T03:19:16Z"
  },
  "request_id": "8d9f423c-8766-4b6a-9952-275a88ac1ce3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
