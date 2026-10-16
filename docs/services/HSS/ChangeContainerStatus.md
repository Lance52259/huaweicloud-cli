# ChangeContainerStatus

管理容器生命周期。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/kubernetes/{{container_name}}/container/isolate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --container_name
    required    string    path    **参数解释**：
    容器名称
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --container_id
    required    string    query    **参数解释**：
    容器ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --opr
    required    string    query    **参数解释**：
    操作类型
    **约束限制**:
    必填
    **取值范围**:
    - Recover：恢复。
    - Pause：暂停。
    - Kill：杀死。
    - Isolate：隔离。
    
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

1. 执行 `hcloud HSS ChangeContainerStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeContainerStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "container_name": "value",
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "opr": "value"
  }
}
```

```bash
hcloud HSS ChangeContainerStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度1-256位
  container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    字符长度1-256位
  success
    boolean    **参数解释**:
    是否成功
    **取值范围**:
    - true：是。
    - false：否。
  new_status
    string    **参数解释**：
    状态
    **取值范围**：
    - Running：运行中。
    - Terminated：终止。
    - Waiting：等待。
    - Isolated：已隔离。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "container_id": "xxx",
  "container_name": "container_name_example",
  "new_status": "Running",
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
