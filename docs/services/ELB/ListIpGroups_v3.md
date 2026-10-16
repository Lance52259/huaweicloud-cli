# ListIpGroups

查询IP地址组列表。[荷兰region不支持IP地址组功能，请勿使用。](tag:dt)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/ipgroups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    array<string>    query    **参数解释**：IP地址组的描述。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：
    *enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:ipgroups:list权限。
    如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **参数解释**：IP地址组的ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ip_list
    optional    array<string>    query    **参数解释**：IP地址组的IP地址。若一次传入多个，则查询满足任意一个IP地址的所有IP地址组。
    注意：不管是单个IP、网段还是连续地址段，都全匹配查询。比如存在IP地址组的IP地址是127.0.0.1-127.0.0.10，则需要传入ip_list=127.0.0.1-127.0.0.10 才能查询到。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --name
    optional    array<string>    query    **参数解释**：IP地址组的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
```

## 请求示例

1. 执行 `hcloud ELB ListIpGroups/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListIpGroups/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_list": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true
  }
}
```

```bash
hcloud ELB ListIpGroups/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ipgroups.[N].id
    string    **参数解释**：IP地址组的ID。
    
    **取值范围**：不涉及
  ipgroups.[N].name
    string    **参数解释**：IP地址组的名称。
    
    **取值范围**：不涉及
  ipgroups.[N].description
    string    **参数解释**：IP地址组的描述信息。
    
    **取值范围**：不涉及
  ipgroups.[N].ip_list.[N].ip
    string    **参数解释**：IP地址组中的IP地址。
    
    **取值范围**：IP地址段格式为ip-ip，例如192.168.1.2-192.168.2.253或者2001:0DB8:02de::0e12-2001:0DB8:02de::0e13，终止IP需要大于起始IP。
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  ipgroups.[N].ip_list.[N].description
    string    **参数解释**：IP地址组中ip的备注信息。
    
    **取值范围**：长度为0-255个字符。
  ipgroups.[N].listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  ipgroups.[N].project_id
    string    **参数解释**：IP地址组的项目ID。
    
    **取值范围**：不涉及
  ipgroups.[N].enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  ipgroups.[N].created_at
    string    **参数解释**：IP地址组的创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  ipgroups.[N].updated_at
    string    **参数解释**：IP地址组的更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ipgroups": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "1d321f77-bc7b-45d3-9cfe-d7c0b65a3620"
  },
  "request_id": "8d9f423c-8766-4b6a-9952-275a88ac1ce3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
