# ShowIsapComponent

展示组件详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ShowIsapComponent/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ShowIsapComponent/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ShowIsapComponent/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
