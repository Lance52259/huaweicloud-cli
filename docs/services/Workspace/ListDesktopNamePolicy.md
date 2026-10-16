# ListDesktopNamePolicy

获取桌面名称策略，用于自动生成桌面名称。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-name-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_contain_user
    optional    boolean    query    是否包含用户名的桌面名称策略。
    - true 包含
    - false 不包含
  --limit
    optional    integer    query    用于分页查询，取值范围0-100，默认值100。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --policy_id
    optional    string    query    策略id。
  --policy_name
    optional    string    query    策略名称，由数字、字母、中文、下划线组成，必须以字母或下划线开头，长度范围为1~30个字符，支持模糊筛选。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopNamePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopNamePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_contain_user": true,
    "limit": 1,
    "offset": 1,
    "policy_id": "value",
    "policy_name": "value"
  }
}
```

```bash
hcloud Workspace ListDesktopNamePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktop_name_policy_infos.[N].policy_id
    string    策略id。
  desktop_name_policy_infos.[N].policy_name
    string    策略名称。
  desktop_name_policy_infos.[N].name_prefix
    string    策略前缀。
  desktop_name_policy_infos.[N].digit_number
    integer    策略后缀有效位数。
  desktop_name_policy_infos.[N].start_number
    integer    策略后缀起始数字。
  desktop_name_policy_infos.[N].single_domain_user_inc
    integer    是否单用户名递增。
    - 1 单用户名递增。
    - 0 租户递增。
  desktop_name_policy_infos.[N].is_default_policy
    boolean    是否为默认策略，true默认策略。
  desktop_name_policy_infos.[N].is_contain_user
    boolean    是否包含用户名的桌面名称策略，true包含。
  desktop_name_policy_infos.[N].prefix_truncation_enabled
    boolean    当名称前缀加数字长度生成的桌面名称长度超15位时，是否截断名称前缀部分。
  total_count
    integer    查询返回总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktop_name_policy_infos": [
    {
      "digit_number": 0,
      "is_contain_user": false,
      "is_default_policy": false,
      "name_prefix": "string",
      "policy_id": "string",
      "policy_name": "string",
      "prefix_truncation_enabled": false,
      "single_domain_user_inc": 0,
      "start_number": 0
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
