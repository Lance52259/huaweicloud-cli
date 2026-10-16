# ShowRealtimeSessionTaskStatus

查看收集目标实例截止当前时间点的全部实时会话信息任务状态。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/realtime-session-task`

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
    required    string    path    参数解释：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ShowMysqlInstanceList.html)。
    
    约束限制：
    
    不涉及。
    
    取值范围：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    默认取值：
    
    不涉及。
  --node_id
    required    string    path    **参数解释**：
    
    节点ID。
    获取方法请参见[查询实例详情信息](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --request_id
    required    string    query    **参数解释**：
    
    收集全部实时会话信息任务ID。
    
    获取方法请参见[收集全部实时会话信息](https://support.huaweicloud.com/api-taurusdb/CollectRealtimeSession.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowRealtimeSessionTaskStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowRealtimeSessionTaskStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "request_id": "value"
  }
}
```

```bash
hcloud GaussDB ShowRealtimeSessionTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    
    收集全部实时会话信息任务状态。
    
    **取值范围**：
    
    - running: 运行中。
    - finished：已完成。
    - error: 发生错误。
    - unrecognized：未识别状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"finished\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
