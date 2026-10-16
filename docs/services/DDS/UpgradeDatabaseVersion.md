# UpgradeDatabaseVersion

升级数据库补丁版本。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID，可以调用“查询实例列表和详情-QueryingInstancesandDetails”接口获取。如果未申请实例，可以调用“创建实例-CreatingaDBInstance”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --is_delayed
    optional    boolean    body    **参数解释：**
    实例是否在可维护时间窗内自动升级。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：表示延迟升级，实例将在可维护时间窗内自动升级。
    - false：表示立即升级。
    **默认取值：**
    false。
  --upgrade_mode
    optional    string    body    **参数解释：**
    升级模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - minimized_interrupt_time：表示中断时间最短优先模式：升级过程对业务影响相对较小的升级方式。
    - minimized_upgrade_time：表示升级时长最短优先模式：升级过程时长相对较快的升级方式。
    **默认取值：**
    minimized_interrupt_time。
```

## 请求示例

```bash
hcloud DDS UpgradeDatabaseVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释：**
    任务ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "55e166d2-83ad-425f-b887-3503de03dc9b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
