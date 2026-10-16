# ListIntelligentKillSessionHistory

查询智能Kill会话历史记录。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/intelligent-kill-session/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    integer    query    **参数解释**：
    
    所需查询的结束时间戳。
    
    **约束限制**：
    
    "end_time"参数值需要大于"start_time"参数值。
    
    **取值范围**：
    
    格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区。传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    query    **参数解释**：
    
    节点ID，此参数是节点的唯一标识。
    
    获取方法请参见[查询实例详情](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --start_time
    required    integer    query    **参数解释**：
    
    所需查询的起始时间戳。
    
    **约束限制**：
    
    "start_time"参数值需要小于"end_time"参数值。
    
    **取值范围**：
    
    格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区。传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    100。
  --offset
    optional    string    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    >=0。
    
    **默认取值**：
    
    0。
```

## 请求示例

1. 执行 `hcloud GaussDB ListIntelligentKillSessionHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListIntelligentKillSessionHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": "value",
    "node_id": "value",
    "offset": "value",
    "start_time": 1
  }
}
```

```bash
hcloud GaussDB ListIntelligentKillSessionHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  intelligent_kill_session_histories.[N].task_id
    string    **参数解释**：
    
    智能Kill会话动作任务ID。
    
    **取值范围**：
    
    不涉及。
  intelligent_kill_session_histories.[N].start_time
    integer    **参数解释**：
    
    智能Kill会话动作起始时间。
    
    **取值范围**：
    
    开始执行智能Kill会话动作时刻的秒级时间戳。
  intelligent_kill_session_histories.[N].end_time
    integer    **参数解释**：
    
    智能Kill会话动作结束时间。
    
    **取值范围**：
    
    结束执行智能Kill会话动作时刻的秒级时间戳。
  intelligent_kill_session_histories.[N].download_link
    string    **参数解释**：
    
    智能Kill会话历史记录下载链接。
    
    **取值范围**：
    
    不涉及。
  total_count
    integer    **参数解释**：
    
    数据总数。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "intelligent_kill_session_histories": [
    {
      "download_link": "https://download_link_1",
      "end_time": 1774873540,
      "start_time": 1774873540,
      "task_id": "1774873478588"
    },
    {
      "download_link": "https://download_link_2",
      "end_time": 1774873618,
      "start_time": 1774873618,
      "task_id": "1774873605464"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
