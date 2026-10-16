# ShowUpgradeDbMajorVersionStatus

查询大版本检查状态或升级状态。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/major-version/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --action
    required    string    query    要查询的状态
    check：查询升级预检查的状态。
    upgrade：查询大板本升级的状态。
```

## 请求示例

```bash
hcloud RDS ShowUpgradeDbMajorVersionStatus --cli-profile=profileName --project_id=value --instance_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"status\": \"success \",\n\"target_version\": \"14.4.1\",\n\"start_time\":\"2023-03-06T02:33:49+0800\",\n\"detail\": \" detail\": \"2023-03-06 18:33:26 --- pg_upgrade check task \t\t\t\t begin\\n2023-03-06 18:34:40 --- pg_upgrade check on master: \t\t\t [user_check_report]User check success \"\n}"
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
