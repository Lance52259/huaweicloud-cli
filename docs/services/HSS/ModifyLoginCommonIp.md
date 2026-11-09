# ModifyLoginCommonIp

添加、编辑或删除常用登录IP地址。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/setting/login-common-ip`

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
  --host_id_list.[N]
    required    array<string>    body    **参数解释**：
    服务器ID列表,不可为NULL,删除常用登录IP时,需要将服务器ID列表置为空列表[]。
    **取值范围**：
    最小值0，最大值200
  --ip_addr
    required    string    body    **参数解释**：
    登录IP或登录网段,登录网段由IP地址和掩码组成,以'/'连接。
    **取值范围**：
    字符长度1-128位
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ModifyLoginCommonIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ModifyLoginCommonIp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "host_id_list": [
      {}
    ],
    "ip_addr": "192.168.10.0/255.255.255.0"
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
hcloud HSS ModifyLoginCommonIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
