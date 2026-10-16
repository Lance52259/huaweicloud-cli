# ShowIsapComponent

展示组件详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    组件ID
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    每页数量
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

1. 执行 `hcloud SecMaster ShowIsapComponent/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ShowIsapComponent/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ShowIsapComponent/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  component_id
    string    组件id.
  component_name
    string    组件名称
  create_time
    integer    毫秒时间戳
  description
    string    相关描述
  history_version
    string    历史版本
  maintainer
    string    保持
  time_zone
    string    时区
  update_time
    integer    毫秒时间戳
  upgrade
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
  upgrade_fail_message
    string    更新失败的消息
  version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "component_id": "1603635xxx1444",
  "component_name": "logstash",
  "create_time": 1671171503419,
  "description": "Logstash is an engine.",
  "history_version": "",
  "maintainer": "system",
  "time_zone": "",
  "update_time": 1671171503419,
  "upgrade": "NEED_UPGRADE",
  "upgrade_fail_message": "",
  "version": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
