# RemoveLoginWhiteList

删除登录白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`DELETE /v5/{{project_id}}/event/white-list/login`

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
  --data_list.[N].login_ip
    optional    string    body    **参数解释**：
    登录源IP
    **取值范围**：
    字符长度1-256位
  --data_list.[N].login_user_name
    optional    string    body    **参数解释**：
    登录用户名
    **取值范围**：
    字符长度1-256位
  --data_list.[N].private_ip
    optional    string    body    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  --delete_all
    optional    boolean    body    是否删除所有白名单内容
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS RemoveLoginWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS RemoveLoginWhiteList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_list": [
      {
        "login_ip": "127.0.0.1",
        "login_user_name": "root",
        "private_ip": "string"
      }
    ],
    "delete_all": true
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
hcloud HSS RemoveLoginWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
