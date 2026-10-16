# SaveClusterDescriptionInfo

修改集群描述信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/description`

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
  --namespace
    optional    string    query    **参数解释**：
    命名空间。
    **约束限制**：
    固定值DWS，不填也是DWS。
    **取值范围**：
    DWS
    **默认取值**：
    DWS
  --description_info
    required    string    body    **参数解释**:
    集群描述信息。
    **取值范围**:
    不涉及。
```

## 请求示例

```bash
hcloud DWS SaveClusterDescriptionInfo --cli-profile=profileName --project_id=value --cluster_id=value --description_info=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    不涉及。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "DWS.0000",
  "error_msg": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
