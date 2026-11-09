# AddAppWhitelistPolicyProcess

新增进程白名单策略进程。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/app/{{policy_id}}/process`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释**：
    策略ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  --host_id
    required    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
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
  --process_info_list.[N].cmdline
    optional    string    body    **参数解释**：
    进程命令行
    **约束限制**：
    不涉及
  --process_info_list.[N].container_id
    optional    string    body    **参数解释**:
    容器ID
    **取值范围**:
    字符长度1-128位
  --process_info_list.[N].file_size
    optional    integer    body    **参数解释**:
    文件大小
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  --process_info_list.[N].process_hash
    optional    string    body    进程hash
  --process_info_list.[N].process_name
    optional    string    body    **参数解释**：
    进程名称
    **取值范围**：
    字符长度1-128位
  --process_info_list.[N].process_path
    optional    string    body    **参数解释**：
    进程路径
    **取值范围**：
    字符长度1-256位
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS AddAppWhitelistPolicyProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddAppWhitelistPolicyProcess --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "process_info_list": [
      {
        "cmdline": 33271,
        "container_id": "cce6666",
        "file_size": 16155648,
        "process_hash": "string",
        "process_name": "string",
        "process_path": "string"
      }
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS AddAppWhitelistPolicyProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
