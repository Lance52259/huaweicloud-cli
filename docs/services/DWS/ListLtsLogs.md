# ListLtsLogs

获取LTS日志列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/lts-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    不限制。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud DWS ListLtsLogs --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_status
    string    **参数解释**：
    日志开启状态。
    **取值范围**：
    - OPEN：开启。
    - CLOSE：关闭。
    - DELETE：集群已删除。
  lts_access_list.[N].status
    string    **参数解释**：
    配置状态。
    **取值范围**：
    - OPEN：开启。
    - CLOSE：关闭。
    - ARCHIVED：历史日志流，不再上报但仍保留LTS访问入口。
  lts_access_list.[N].id
    string    **参数解释**：
    日志ID。
    **取值范围**：
    不涉及。
  lts_access_list.[N].log_type
    string    **参数解释**：
    日志类型。
    **取值范围**：
    - messages：系统日志。
    - expand：扩容日志。
    - roach-controller：roach服务端日志。
    - audit：审计日志。
    - gtm：gtm日志。
    - roach-agent：roach客户端日志。
    - cms：cms日志。
    - CN：dws-CN节点日志。
    - upgrade: 升级日志。
    - DN: dws-DN节点日志。
  lts_access_list.[N].log_desc
    string    **参数解释**：
    日志描述。
    **取值范围**：
    不涉及。
  lts_access_list.[N].access_url
    string    **参数解释**：
    LTS日志访问URL。
    **取值范围**：
    不涉及。
  lts_access_list.[N].report_interval
    integer    **参数解释**：
    日志上报频率，单位秒。
    **约束限制**：
    仅 status=OPEN 的日志流返回此字段，ARCHIVED 状态不返回。
    **取值范围**：
    5~60。
  lts_access_list.[N].max_report_size
    integer    **参数解释**：
    单次上报大小，单位字节。
    **约束限制**：
    仅 status=OPEN 的日志流返回此字段，ARCHIVED 状态不返回。
    **取值范围**：
    51200~1048576。
  count
    integer    **参数解释**：
    总数量。
    **取值范围**：
    大于等于0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_status": "OPEN",
  "count": 2,
  "lts_access_list": [
    {
      "access_url": "/lts/?region=cn-north-7\u0026locale=#/cts/logEventsLeftMenu/events?groupId=b6680a92-e14f-4a7d-b669-4f702db806f7\u0026groupName=s-5\u0026topicId=1a9fe6d0-d383-4d58-adb6-2c26d229944e\u0026topicName=messages\u0026epsId=0",
      "id": "c0c4e5f2-9b2a-4b47-a649-baf40b33e2e0",
      "log_desc": "operating system messages log",
      "log_type": "messages",
      "status": "OPEN"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
