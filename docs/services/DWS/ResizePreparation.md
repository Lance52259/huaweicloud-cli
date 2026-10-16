# ResizePreparation

下发扩容配置文件，完成扩容准备工作。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/resize-with-existed-nodes/preparation`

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
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --is_retry
    required    boolean    body    **参数解释**：
    是否是扩容准备重试。
    **约束限制**：
    不涉及。
    **取值范围**：
    true：扩容准备重试；
    false：首次进行扩容准备；
    **默认取值**：
    false
  --num_node
    required    integer    body    **参数解释**：
    扩容节点数。
    **取值范围：**
    大于等于3。
```

## 请求示例

```bash
hcloud DWS ResizePreparation --cli-profile=profileName --project_id=value --cluster_id=value --is_retry=true --num_node=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    扩容准备的Job_id。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "2c9080f9995fc020019960f54541002c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
