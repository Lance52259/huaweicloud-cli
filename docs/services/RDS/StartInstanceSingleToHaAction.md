# StartInstanceSingleToHaAction

单机转主备实例。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 04 /v3/{{project_id}}/instances/{{instance_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --single_to_ha.az_code_new_node
    required    string    body    实例节点可用区码（AZ）。
  --single_to_ha.ad_domain_info.domain_admin_account_name
    optional    string    body    域管理员账号名
  --single_to_ha.ad_domain_info.domain_admin_pwd
    optional    string    body    域管理员密码
  --single_to_ha.dsspool_id
    optional    string    body    Dec用户专属存储ID，每个az配置的专属存储不同，实例节点所在专属存储ID，仅支持DEC用户创建时使用。
  --single_to_ha.is_auto_pay
    optional    boolean    body    仅包周期实例进行单机转主备时可指定，表示是否自动从客户的账户中支付。
    - true，为自动支付。
    - false，为手动支付，默认该方式。
```

## 请求示例

1. 执行 `hcloud RDS StartInstanceSingleToHaAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS StartInstanceSingleToHaAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "single_to_ha": {
      "ad_domain_info": {
        "domain_admin_account_name": "value",
        "domain_admin_pwd": "value"
      },
      "az_code_new_node": "value",
      "dsspool_id": "value",
      "is_auto_pay": true
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartInstanceSingleToHaAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
