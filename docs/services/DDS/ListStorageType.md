# ListStorageType

查询当前区域下的数据库磁盘类型。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/storage-type`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_name
    optional    string    query    数据库版本类型：
    - 取值为“DDS-Community”。
```

## 请求示例

```bash
hcloud DDS ListStorageType --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage_type.[N].name
    string    磁盘类型名称，可能取值如下：
    - ULTRAHIGH，表示SSD。
  storage_type.[N].az_status.{*}
    string    其中key是可用区编号，value是规格所在az的状态，包含以下状态：
    - normal，在售。
    - unsupported，暂不支持该规格。
    - sellout，售罄。
  dss_pool_info.[N].az_name
    string    专属存储池所在az
  dss_pool_info.[N].free_capacity_gb
    string    专属存储池免费空间大小，单位GB
  dss_pool_info.[N].dss_pool_volume_type
    string    专属存储池磁盘类型名称，可能取值如下：
     - ULTRAHIGH，表示SSD。
  dss_pool_info.[N].dss_pool_id
    string    专属存储池ID
  dss_pool_info.[N].dss_pool_status
    string    专属存储池当前状态，可能取值如下：
    - available，表示可用。
    - deploying，表示正在部署。
    - enlarging，表示正在扩容。
    - frozen，表示冻结。
    - sellout，表示售罄。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dss_pool_info": [
    {
      "az_name": "az1xahz",
      "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
      "dss_pool_status": "available",
      "dss_pool_volume_type": "ULTRAHIGH",
      "free_capacity_gb": 150
    }
  ],
  "storage_type": [
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "name": "ULTRAHIGH"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
