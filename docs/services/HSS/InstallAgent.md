# InstallAgent

安装agent

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/setting/agents/install-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id_list
    required    string    query    **参数解释**:
    服务器id列表,有多个hostId的时使用逗号拼接
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-3200
    **默认取值**:
    不涉及
  --login_type
    required    string    query    **参数解释**:
    登录类型
    **约束限制**:
    不涉及
    **取值范围**:
    - single_password
    - single_sshKey
    - dew
    - ssh_key
    - password
    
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
  --file
    optional    array<object>    query    密码或者密钥模板文件
  --host_group_id
    optional    string    query    **参数解释**:
    服务器组id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128
    **默认取值**:
    不涉及
  --login_password
    optional    string    query    **参数解释**:
    登录密码
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --login_port
    optional    integer    query    **参数解释**:
    登录端口
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --login_user
    optional    string    query    **参数解释**:
    登录用户
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --root_password
    optional    string    query    **参数解释**:
    root密码
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --root_permission
    optional    string    query    **参数解释**:
    是否允许root直连
    **约束限制**:
    不涉及
    **取值范围**:
    - true：允许
    - false：不允许
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS InstallAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS InstallAgent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file": [
      "value1"
    ],
    "host_group_id": "value",
    "host_id_list": "value",
    "login_password": "value",
    "login_port": 1,
    "login_type": "value",
    "login_user": "value",
    "root_password": "value",
    "root_permission": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS InstallAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
