# ShowResizePreparation

获取扩容准备信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/resize-with-existed-nodes/preparation`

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
```

## 请求示例

```bash
hcloud DWS ShowResizePreparation --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    扩容准备的状态。
    **取值范围**：
    INIT：扩容准备初始化中；
    PREPARING：扩容准备进行中；
    FAIL：扩容准备失败；
    SUCCESS：扩容准备成功；
    WAIT_RETRY：等待扩容准备重试；
  is_support
    boolean    **参数解释**：
    是否支持扩容准备。
    **取值范围**：
    true：支持扩容准备；
    false：不支持扩容准备；
  progress
    string    **参数解释**：
    扩容准备进度。
    **取值范围**：
    不涉及
  instance_ids.[N]
    array<string>    **参数解释**：
    扩容准备的节点ID;
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_ids": [
    "100073a65-9299-47e6-92a3-2af30085f3b8",
    "002ed719-14c6-47b2-875e-37cf422d6b9f",
    "005111f4-0e8e-4b0c-82de-6250a7022d2c"
  ],
  "is_support": true,
  "progress": "75%",
  "status": "PREPARING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
