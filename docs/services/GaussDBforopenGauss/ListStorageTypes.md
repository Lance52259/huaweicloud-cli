# ListStorageTypes

查询指定数据库引擎对应的磁盘类型。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/storage-type`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --version
    required    string    query    数据库版本号。
  --ha_mode
    optional    string    query    实例类型：
    enterprise(企业版)，
    centralization_standard(主备版)，不区分大小写。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListStorageTypes --cli-profile=profileName --project_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage_type.[N].name
    string    磁盘类型名称，可能取值如下：
    - ULTRAHIGH，表示SSD。
    - ESSD,表示急速云盘
  storage_type.[N].az_status.{*}
    string    其中key是可用区编号，value是规格所在az的状态，包含以下状态：
    - normal，在售。
    - unsupported，暂不支持该规格。
    - sellout，售罄。
  storage_type.[N].support_compute_group_type.[N]
    array<string>    性能规格，包含以下状态：
    - normal：通用增强型。
    - normal2：通用增强Ⅱ型。
    - armFlavors：鲲鹏通用计算增强型。
    - armFlavors2Shared：鲲鹏通用计算增强II型（共享型）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
