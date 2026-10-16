# ListProjectConfigs

查询项目配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/config`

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
  --config_name_list.[N]
    required    array<string>    body    配置名称列表
```

## 请求示例

1. 执行 `hcloud HSS ListProjectConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListProjectConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config_name_list": [
      {}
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
hcloud HSS ListProjectConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].config_name
    string    配置名称，包含如下
       - password_min_len ：密码最小长度
       - password_digit_min_num ：密码中最少包含数字数量
       - password_upper_letter_min_num ：密码中最少包含大写字母数量
       - password_lower_letter_min_num ：密码中最少包含小写字母数量
       - password_special_char_min_num ：密码中最少包含特殊字符数量
       - weakpwd: 自定义弱口令策略
  data_list.[N].config_value
    string    配置内容
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "config_name": "password_min_len",
      "config_value": "8"
    },
    {
      "config_name": "password_digit_min_num",
      "config_value": "1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
