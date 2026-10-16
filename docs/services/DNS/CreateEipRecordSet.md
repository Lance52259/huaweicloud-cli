# CreateEipRecordSet

设置弹性公网IP的反向解析记录。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`PATCH 01 /v2/reverse/floatingips/{{region}}:{{floatingip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --floatingip_id
    required    string    path    弹性公网IP（EIP）的ID。
  --region
    required    string    path    租户的区域信息。
  --ptrdname
    required    string    body    反向解析记录对应的域名。
  --description
    optional    string    body    对反向解析记录的描述。
  --enterprise_project_id
    optional    string    body    反向解析关联的企业项目ID，长度不超过36个字符。默认值为0。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **取值范围：**
    - 不能为空。
    - 对于同一资源键的取值唯一。
    - 长度不超过128个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值。
    **取值范围：**
    - 可以为空。
    - 长度不超过255个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
  --ttl
    optional    integer    body    反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。取值范围：1～2147483647
```

## 请求示例

1. 执行 `hcloud DNS CreateEipRecordSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreateEipRecordSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "ptrdname": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl": 1
  },
  "path": {
    "floatingip_id": "value",
    "region": "value"
  }
}
```

```bash
hcloud DNS CreateEipRecordSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    反向解析记录的ID，格式形如{region}:{floatingip_id}。
  ptrdname
    string    反向解析记录对应的域名。
  description
    string    对反向解析记录的描述。
  ttl
    integer    反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
  address
    string    弹性公网IP的IP地址。
  status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - ERROR：失败
  action
    string    **参数解释：**
    对该资源的当前操作。
    **取值范围：**
    - CREATE：创建操作
    - UPDATE：更新操作
    - DELETE：删除操作
    - NONE：无操作
  links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  enterprise_project_id
    string    反向解析关联的企业项目ID，长度不超过36个字符。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "action": "CREATE",
  "address": "10.154.52.138",
  "description": "Description for this PTR record",
  "enterprise_project_id": 0,
  "id": "region_id:c5504932-bf23-4171-b655-b87a6bc59334",
  "links": {
    "self": "https://Endpoint/v2/reverse/floatingips/region_id:c5504932-bf23-4171-b655-b87a6bc59334"
  },
  "ptrdname": "www.example.com.",
  "status": "PENDING_CREATE",
  "ttl": 300
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
