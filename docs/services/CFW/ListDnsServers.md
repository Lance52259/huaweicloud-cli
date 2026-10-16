# ListDnsServers

查询DNS服务器列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dns/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，配置后可根据企业项目过滤不同企业项目下的资产，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0
  --fw_instance_id
    optional    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    每页显示个数
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --offset
    optional    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    不涉及
    **取值范围**：
    大于或等于0
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud CFW ListDnsServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListDnsServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CFW ListDnsServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    integer    **参数解释**：
    域名服务器id
    **取值范围**：
    不涉及
  data.[N].is_applied
    integer    **参数解释**：
    域名服务器是否应用
    **取值范围**：
    - 0：否
    - 1：是
  data.[N].is_customized
    integer    **参数解释**：
    域名服务器是否是用户自定义的dns服务器
    **取值范围**：
    - 0：否
    - 1：是
  data.[N].server_ip
    string    **参数解释**：
    DNS服务器IP
    **取值范围**：
    不涉及
  data.[N].status
    integer    **参数解释**：
    dns服务器解析状态
    **取值范围**：
    0：解析域名的频率正常
    1：解析域名的频率缓慢
    2：解析域名异常
  data.[N].health_check_domain_name
    string    **参数解释**：
    健康检查域名
    **取值范围**：
    不涉及
  total
    integer    **参数解释**：
    dns服务器总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "health_check_domain_name": "www.test1.com",
      "id": 7106,
      "is_applied": 1,
      "is_customized": 0,
      "server_ip": "114.114.114.114",
      "status": 2
    },
    {
      "health_check_domain_name": "www.test1.com",
      "id": 7111,
      "is_applied": 0,
      "is_customized": 0,
      "server_ip": "119.29.29.29",
      "status": 2
    },
    {
      "health_check_domain_name": "www.test1.com",
      "id": 7107,
      "is_applied": 1,
      "is_customized": 0,
      "server_ip": "223.5.5.5",
      "status": 2
    }
  ],
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
