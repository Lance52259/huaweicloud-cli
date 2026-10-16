# UpdateDesktopNamePolicy

更新桌面名称策略，用于自动生成桌面名称。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/desktop-name-policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    策略ID。
  --digit_number
    optional    integer    body    策略后缀有效位数。
  --is_default_policy
    optional    boolean    body    是否为默认策略，true默认策略。
  --name_prefix
    optional    string    body    策略前缀。
  --policy_name
    optional    string    body    策略名称，由数字、字母、中文、下划线组成，必须以字母或下划线开头，长度范围为1~30个字符。
  --prefix_truncation_enabled
    optional    boolean    body    当名称前缀加数字长度生成的桌面名称长度超15位时，是否截断名称前缀部分。
  --single_domain_user_inc
    optional    integer    body    是否单用户名递增。
    - 1 单用户名递增。
    - 0 租户递增。
  --start_number
    optional    integer    body    策略后缀起始数字。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateDesktopNamePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateDesktopNamePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "digit_number": 1,
    "is_default_policy": true,
    "name_prefix": "value",
    "policy_name": "value",
    "prefix_truncation_enabled": true,
    "single_domain_user_inc": 1,
    "start_number": 1
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateDesktopNamePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
