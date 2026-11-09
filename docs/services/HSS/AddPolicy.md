# AddPolicy

添加防护策略：创建防护策略，包含策略名称、相关规则开启状态、防护动作以及检测规则配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/rasp/policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_name
    required    string    query    策略名称
  --enterprise_project_id
    optional    string    query    企业项目ID，查询所有企业项目时填写：all_granted_eps
  --os_type
    optional    string    query    操作系统类型，包含如下2种。
    - Linux
    - Windows
  --feature_list.[N].chk_feature_id
    optional    integer    body    检测特性规则ID
  --feature_list.[N].enabled
    optional    integer    body    开启状态 0 关闭 1 开启
  --feature_list.[N].feature_configure
    optional    string    body    检测特性规则配置信息
  --feature_list.[N].protective_action
    optional    integer    body    防护动作 1 检测  2 检测并阻断/拦截
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS AddPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "feature_list": [
      {
        "chk_feature_id": 1,
        "enabled": 1,
        "feature_configure": "/guiserver/rule/create;/guiserver/rule/update",
        "protective_action": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "os_type": "value",
    "policy_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS AddPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
