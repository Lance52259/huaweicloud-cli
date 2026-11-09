# ChangeBlockedIp

解除已拦截IP。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/event/blocked-ip`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --data_list.[N].host_id
    optional    string    body    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  --data_list.[N].login_type
    optional    string    body    **参数解释**：
    登录类型
    **约束限制**:
    不涉及
    **取值范围**:
    - mysql：mysql服务。
    - rdp：rdp服务。
    - ssh：ssh服务。
    - vsftp：vsftp服务。
    
    **默认取值**:
    不涉及
  --data_list.[N].src_ip
    optional    string    body    攻击源IP
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ChangeBlockedIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeBlockedIp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_list": [
      {
        "host_id": "string",
        "login_type": "ssh",
        "src_ip": "127.0.0.1"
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
hcloud HSS ChangeBlockedIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
