# ModifyProjectConfigs

修改项目配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/config`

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
  --cascade
    optional    boolean    body    是否级联修改。若配置为true且enterprise_project_id=all_granted_eps时，对所有企业项目进行修改；配置为false且enterprise_project_id=all_granted_eps时，仅对all_granted_eps修改；其他场景该字段不生效。
  --config_info_list.[N].config_name
    optional    string    body    配置名称，包含如下
       - password_min_len ：密码最小长度
       - password_digit_min_num ：密码中最少包含数字数量
       - password_upper_letter_min_num ：密码中最少包含大写字母数量
       - password_lower_letter_min_num ：密码中最少包含小写字母数量
       - password_special_char_min_num ：密码中最少包含特殊字符数量
       - weakpwd: 自定义弱口令策略
  --config_info_list.[N].config_value
    optional    string    body    配置内容
```

## 请求示例

1. 执行 `hcloud HSS ModifyProjectConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ModifyProjectConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cascade": true,
    "config_info_list": [
      {
        "config_name": "value",
        "config_value": "value"
      }
    ]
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
hcloud HSS ModifyProjectConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
