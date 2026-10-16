# BatchValidateRepoNames

批量检查仓库名

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repository-names/validations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    optional    integer    body    **参数解释：**
    代码组ID，若需要检查的仓库名称在项目根目录下可不传此参数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    1-2147483647
  --name
    optional    string    body    **参数解释：**
    仓库名。
    **约束限制：**
    - 必填。
    - 大小写字母、数字、下划线开头，可包含大小写字母、数字、中划线、下划线、英文句点，但不能以.git、.atom或.结尾
    - 代码总路径长度（代码组名称和仓库名称总长度）不超过256字符
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --project_id
    optional    string    body    **参数解释：**
    项目ID。
    **约束限制：**
    必填。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo BatchValidateRepoNames/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "error_message": null,
    "group_id": null,
    "name": "ff123",
    "project_id": "7efec10fa1704f07aa118ea3d5a93413",
    "result": true
  },
  {
    "error_message": "已存在同名仓库或代码组",
    "group_id": null,
    "name": "r1",
    "project_id": "7efec10fa1704f07aa118ea3d5a93413",
    "result": false
  },
  {
    "error_message": "已存在同名仓库或代码组",
    "group_id": 2111926488,
    "name": "fff",
    "project_id": "7efec10fa1704f07aa118ea3d5a93413",
    "result": false
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
