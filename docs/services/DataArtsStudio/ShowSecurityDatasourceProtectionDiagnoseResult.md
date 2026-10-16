# ShowSecurityDatasourceProtectionDiagnoseResult

查询数据源防护模块诊断结果

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/diagnose/datasource-protection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowSecurityDatasourceProtectionDiagnoseResult --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    诊断任务id
  scanning
    boolean    是否正在扫描
  check_time
    integer    最新检测时间。
  kerberos.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  kerberos.kerberos_info.[N].cluster_id
    string    集群id
  kerberos.kerberos_info.[N].cluster_name
    string    集群名称
  kerberos.kerberos_info.[N].status
    boolean    是否开启了kerberos认证,true:开启，false:未开启
  public_network_access.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  public_network_access.public_network_info.[N].cluster_id
    string    集群id
  public_network_access.public_network_info.[N].cluster_name
    string    集群名称
  public_network_access.public_network_info.[N].status
    boolean    是否开启了公网访问,true:开启，false:未开启
  public_network_access.public_network_info.[N].ip
    string    公网ip地址
  security_group.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  security_group.security_group.[N].cluster_id
    string    集群id
  security_group.security_group.[N].cluster_name
    string    集群名称
  security_group.security_group.[N].security_group_name
    string    安全组名称
  security_group.security_group.[N].group_description
    string    风险说明
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_time": 1716455965000,
  "kerberos": {
    "kerberos_info": [
      {
        "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
        "cluster_name": "mrs_noauth_autotest_do_not_del",
        "status": false
      }
    ],
    "result": "MEDIUM_RISK"
  },
  "public_network_access": {
    "public_network_info": [
      {
        "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
        "cluster_name": "mrs_noauth_autotest_do_not_del",
        "ip": "100.93.6.203",
        "status": true
      }
    ],
    "result": "MEDIUM_RISK"
  },
  "scanning": false,
  "security_group": {
    "result": "MEDIUM_RISK",
    "security_group": [
      {
        "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
        "cluster_name": "mrs_noauth_autotest_do_not_del",
        "group_description": "default",
        "security_group_name": "default"
      }
    ]
  },
  "task_id": "bd10160985ff47dd8f1edf8115a3cec3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
