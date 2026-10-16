# ShowIpdProjectList

查询IPD项目列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/ipd`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --model
    optional    string    query    **参数解释**：
    IPD项目模型id。
    **约束限制**：
    不涉及
    **取值范围**：
    10001（系统设备类）
    10002（独立软件类）
    10003（云服务类型）
    **默认取值**：
    不涉及
  --search
    optional    string    query    **参数解释**：
    项目名称搜索关键字。
    **约束限制**：
    最大256个字符。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud ProjectMan ShowIpdProjectList --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：响应成功
    - error：响应失败
  message
    string    **参数解释**：
    失败信息。
    **取值范围**：
    不涉及
  result.[N].id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    不涉及
  result.[N].name
    string    **参数解释**：
    项目名称。
    **取值范围**：
    不涉及
  result.[N].project_type
    string    **参数解释**：
    项目类型。
    **取值范围**：
    - ipd：IPD项目
    - scrum：scrum项目
    - xboard：看板项目
  result.[N].domain_id
    string    **参数解释**：
    项目空间ID。
    **取值范围**：
    不涉及
  result.[N].model_id
    string    **参数解释**：
    IPD项目模型Id。
    **取值范围**：
    10001（系统设备类）
    10002（独立软件类）
    10003（云服务类型）
  result.[N].accept_rr
    integer    **参数解释**：
    该项目是否接受外部RR（原始需求）。
    **取值范围**：
    - 0：不接受外部RR
    - 1：接受外部RR
  result.[N].category
    string    **参数解释**：
    项目类型，用于区分项目和项目群。
    **取值范围**：
    - Project：项目
    - Group：项目群
  result.[N].created_by_name
    string    **参数解释**：
    项目创建人名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": [
    {
      "domain_id": "982241044173205505",
      "id": "e44fbbd512b6470886b0f95663d4789a",
      "model_id": "10003",
      "name": "IPD-自运营软件/云服务类-0403-0",
      "project_type": "ipd"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
