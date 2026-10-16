# ShowEvaluationProjectDetail

查询评估项目详情。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/evaluation-projects/{{evaluation_project_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --evaluation_project_id
    required    string    path    评估项目ID。
```

## 请求示例

```bash
hcloud UGO ShowEvaluationProjectDetail --cli-profile=profileName --project_id=value --evaluation_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_db_size
    string    数据库大小。
  source_db_schema
    integer    数据库schema个数。
  source_db_cpu
    string    数据库CPU个数。
  source_db_character_set
    string    数据库字符集。
  source_db_os
    string    数据库操作系统。
  source_db_instance_num
    integer    实例数量。
  source_db_ram
    string    数据库内存。
  source_db_info.user_name
    string    用户名。
  source_db_info.connection_string
    string    连接字符串。
  source_db_info.source_db_type
    string    源数据库类型。
  source_db_info.service_name
    string    service名称。
  source_db_info.ip
    string    ip。
  source_db_info.port
    string    port。
  source_db_phy_ram
    string    数据库物理RAM。
  source_db_version
    string    数据库版本。
  source_db_conf
    string    数据库配置。
  source_db_clock
    string    数据库时区。
  evaluation_project_id
    integer    评估项目ID。
  evaluation_project_name
    string    评估项目名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "evaluation_project_id": 230,
  "evaluation_project_name": "best_UGO",
  "source_db_character_set": "ZHS16GBK",
  "source_db_clock": "+00:00",
  "source_db_conf": "Single Instance",
  "source_db_cpu": "2",
  "source_db_info": {
    "connection_string": "100.xx.xxx.xxx:1521:ORCL",
    "ip": null,
    "port": "null",
    "service_name": "orcl",
    "source_db_type": "ORACLE",
    "user_name": "ugo"
  },
  "source_db_instance_num": 1,
  "source_db_os": "Linux x86 64-bit",
  "source_db_phy_ram": "7.62 GB",
  "source_db_ram": "SGA 0.99 GB, PGA 0.2 GB, AMM",
  "source_db_schema": 39,
  "source_db_size": "0.094 TB",
  "source_db_version": "11.2.0.1.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
