# ListCodeSegments

列出代码片段

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/code-segments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --code_segment_id
    optional    string    query    代码片段 ID
  --code_segment_name
    optional    string    query    代码片段名称
  --limit
    optional    integer    query    **参数解释：**
    查询数据限制
    **取值范围：**
    0-1000
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
```

## 请求示例

1. 执行 `hcloud SecMaster ListCodeSegments/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCodeSegments/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "code_segment_id": "value",
    "code_segment_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListCodeSegments/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].code_segment_id
    string    UUID
  records.[N].project_id
    string    项目ID
  records.[N].workspace_id
    string    工作空间ID
  records.[N].code_segment_name
    string    代码段名称
  records.[N].description
    string    代码段描述信息
  records.[N].code
    string    代码片段
  records.[N].create_by
    string    Iam用户ID
  records.[N].create_time
    integer    毫秒时间戳
  records.[N].update_by
    string    Iam用户ID
  records.[N].update_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "records": [
    {
      "code": "with\n  t1 as (\n    select\n      *,\n      appendInfo.login_ip as src_login_ip,\n      ipList as hostip1\n    from\n      s_sec_hss_alarm\n    where\n      appendInfo.event_type = 4004\n      and appendInfo.event_classid = 'login_0002'\n  ),\n  t2 as (\n    select\n      *\n    from\n      s_sec_hss_log\n    where\n      alarmKey = 'login_check_4'\n  ),\n  t3 as (\n    select\n      *,\n      hostName as resource_name,\n      ipList as hostip2\n    from\n      s_sec_hss_alarm\n    where\n      appendInfo.event_type = 1011\n  )\nselect\n  *\nfrom\n  t1,\n  t2,\n  t3\nwhere\n  t1.hostip1 = t2.appendInfo.login_ip\n  and t2.ipList = t3.hostip2",
      "code_segment_id": "28695ffb-629e-4d53-92db-9e978c9a0ca2",
      "code_segment_name": "111111",
      "create_by": "31a71935020041eca4e5126652f2623e",
      "create_time": 1725525663533,
      "description": "",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_by": "31a71935020041eca4e5126652f2623e",
      "update_time": 1725525816221,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    },
    {
      "code": "123",
      "code_segment_id": "5d40c243-dfa7-40f9-802c-5875a766b5eb",
      "code_segment_name": "\u003cimg src=1 onerror=alert(1)\u003e",
      "create_by": "97a32a8e599744d894c47c6fde4a239c",
      "create_time": 1728869586593,
      "description": "",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_by": "97a32a8e599744d894c47c6fde4a239c",
      "update_time": 1728869607339,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
