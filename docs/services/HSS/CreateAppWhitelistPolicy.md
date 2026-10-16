# CreateAppWhitelistPolicy

创建白名单策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/app/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --auto_confirm
    required    boolean    body    是否自动确认学习结果
  --auto_detect
    required    boolean    body    **参数解释**：
    是否自动开启检测
    **取值范围**:
    - true：是
    - false：否
  --host_id_list.[N]
    required    array<string>    body    **参数解释**：
    主机ID列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --intercept
    required    boolean    body    **参数解释**：
    是否开启阻断
    **取值范围**:
    - true：是
    - false：否
  --learning_days
    required    integer    body    **参数解释**:
    策略学习天数
    **取值范围**:
    最小值3，最大值30
  --policy_name
    required    string    body    策略名称
  --policy_type
    required    string    body    **参数解释**：
    进程白名单策略类型
    **取值范围**:
    - block：日常运营模式
  --dir_list.[N]
    optional    array<string>    body    **参数解释**：
    监控目录列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --ext_list.[N]
    optional    array<string>    body    **参数解释**：
    监控文件后缀名列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --specified_dir
    optional    boolean    body    **参数解释**：
    是否指定学习目录
    **约束限制**：
    不涉及
    **取值范围**:
    - true：是
    - false：否
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS CreateAppWhitelistPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateAppWhitelistPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_confirm": true,
    "auto_detect": true,
    "dir_list": [
      {}
    ],
    "ext_list": [
      {}
    ],
    "host_id_list": [
      {}
    ],
    "intercept": true,
    "learning_days": 1,
    "policy_name": "value",
    "policy_type": "value",
    "specified_dir": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS CreateAppWhitelistPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    策略ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_id": "e208b***-f2e8-48bf-a9fe-a8******d900"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
