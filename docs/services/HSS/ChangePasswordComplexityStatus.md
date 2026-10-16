# ChangePasswordComplexityStatus

对口令复杂度检测未通过的主机进行忽略/取消忽略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/baseline/password-complexity/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    query    动作类型
      - ignore ：对口令复杂度检测未通过的主机执行忽略动作
      - unignore ：对已忽略的口令复杂度检测未通过的主机执行取消忽略动作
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
  --host_ids.[N]
    optional    array<string>    body    主机id列表。operate_all=true时不处理host_ids参数。
  --operate_all
    optional    boolean    body    是否是全量操作。每次最多处理1000个主机。
```

## 请求示例

1. 执行 `hcloud HSS ChangePasswordComplexityStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangePasswordComplexityStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "host_ids": [
      {}
    ],
    "operate_all": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ChangePasswordComplexityStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
