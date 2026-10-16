# CreateDataSource

该接口用于创建一个数据源。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ext-data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --data_source_name
    required    string    body    **参数解释**：
    外部数据源名称。
    **取值范围**：
    仅可包含大小写字母、数字、下划线，1到64个字符。
  --type
    required    string    body    **参数解释**：
    数据源类型。
    **取值范围**：
    - OBS: obs数据源。
    - LAKE_FORMATION: lake_formation数据源。
    - MRS: mrs数据源。
  --user_name
    required    string    body    **参数解释**：
    用户名。数据源类型为OBS时，传对应OBS委托名称。
    **取值范围**：
    仅可包含大小写字母、数字、下划线，3到20个字符。
  --connect_info
    optional    string    body    **参数解释**：
    连接的数据库。当数据源为OBS时为必选字段。
    **取值范围**：
    不涉及。
  --data_source_id
    optional    string    body    **参数解释**：
    外部数据源ID。当数据源为MRS时为必选字段。
    **取值范围**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    描述。
    **取值范围**：
    除!<>'=&等特殊字符外的字符。长度256个字符以内。
  --reboot
    optional    boolean    body    **参数解释**：
    是否重启集群。
    **取值范围**：
    不涉及。
  --user_pwd
    optional    string    body    **参数解释**：
    密码。当数据源为MRS时为必选字段。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS CreateDataSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateDataSource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "connect_info": "value",
    "data_source_id": "value",
    "data_source_name": "value",
    "description": "value",
    "reboot": true,
    "type": "value",
    "user_name": "value",
    "user_pwd": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CreateDataSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    数据源ID。
    **取值范围**：
    不涉及。
  job_id
    string    **参数解释**：
    创建数据源任务ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "d303f19c-fbd1-4716-ae04-07d1ff358f22",
  "job_id": "2c9081c88418ed420184197c8bc80001"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
