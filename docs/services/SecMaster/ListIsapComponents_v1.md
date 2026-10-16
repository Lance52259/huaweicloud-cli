# ListIsapComponents

列出组件

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ListIsapComponents/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    组件数量
  records.[N].component_id
    string    组件id.
  records.[N].component_name
    string    组件名称
  records.[N].create_time
    integer    毫秒时间戳
  records.[N].description
    string    相关描述
  records.[N].history_version
    string    历史版本
  records.[N].maintainer
    string    保持
  records.[N].time_zone
    string    时区
  records.[N].update_time
    integer    毫秒时间戳
  records.[N].upgrade
    string    **参数解释**:
    升级
    - NEED_UPGRADE 需要升级
    - UPGRADING 升级中
    - SUCCESS_UPGRADE 升级成功
    - FAIL_UPGRADE 升级失败
    
    **约束限制**
    不涉及
    **取值范围**:
    - NEED_UPGRADE
    - UPGRADING
    - SUCCESS_UPGRADE
    - FAIL_UPGRADE
    
    **默认值**
    不涉及
  records.[N].upgrade_fail_message
    string    更新失败的消息
  records.[N].version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "component_id": "160363xxx1444",
      "component_name": "logstash",
      "create_time": 1671171503419,
      "description": "Logstash is an engine.",
      "history_version": "",
      "maintainer": "sys",
      "time_zone": "",
      "update_time": 1671171503419,
      "upgrade": "NEED_UPGRADE",
      "upgrade_fail_message": "",
      "version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
