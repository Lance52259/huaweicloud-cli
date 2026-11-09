# ModifyProjectConfigs

修改项目配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ModifyProjectConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ModifyProjectConfigs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cascade": true,
    "config_info_list": [
      {
        "config_name": "password_min_len",
        "config_value": 8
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ModifyProjectConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
