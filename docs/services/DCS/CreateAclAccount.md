# CreateAclAccount

"为redis4.0/5.0实例（Cluster集群实例除外）创建权限访问账号，包含读写和只读权限。
如果实例默认账号已开启免密访问，您创建的普通账号不能使用，如需使用普通账号请先关闭默认账号的免密访问。
单机、主备实例默认账号的密码不能带有冒号(:)，否则无法创建普通账号。"


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/accounts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --account_name
    required    string    body    账号名称
    - 以字母开头。
    - 内容由字母、数字、中划线、下划线组成。
    - 长度范围[1~64]个字符。
  --account_password
    required    string    body    账号密码
    - 输入长度为8到64位的字符串。
    - 不能包含正序逆序用户名。
    - 必须包含如下四种字符中的三种组合（不允许包含冒号）：
      - 小写字母
      - 大写字母
      - 数字
      - 特殊字符包括（`~!@#$%^&*()-_=+\|{},<.>/?）
  --account_role
    required    string    body    账号权限
  --description
    optional    string    body    账号描述
```

## 请求示例

1. 执行 `hcloud DCS CreateAclAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateAclAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_name": "value",
    "account_password": "value",
    "account_role": "value",
    "description": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS CreateAclAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4961",
  "error_msg": "Acl account request param invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
