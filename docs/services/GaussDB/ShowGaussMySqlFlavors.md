# ShowGaussMySqlFlavors

获取指定数据库引擎版本对应的规格信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/flavors/{{database_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --database_name
    required    string    path    数据库引擎名称。
  --availability_zone_mode
    required    string    query    规格的可用区模式，现在仅支持"single"、"multi"，不区分大小写。
  --spec_code
    optional    string    query    规格编码。
  --version_name
    optional    string    query    数据库版本号，目前仅支持兼容MySQL 8.0。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowGaussMySqlFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone_mode": "value",
    "spec_code": "value",
    "version_name": "value"
  }
}
```

```bash
hcloud GaussDB ShowGaussMySqlFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].vcpus
    string    CPU大小。例如：1表示1U。
  flavors.[N].ram
    string    内存大小，单位为GB。
  flavors.[N].type
    string    规格类型，取值为arm、x86和generalX86。
    
    - arm：独享型arm规格。
    - x86：独享型x86规格。
    - generalX86：通用型X86规格。
  flavors.[N].id
    string    规格ID，该字段唯一
  flavors.[N].spec_code
    string    资源规格编码，同创建指定的flavor_ref。例如：gaussdb.mysql.xlarge.x86.4。
  flavors.[N].version_name
    string    数据库版本号。
  flavors.[N].instance_mode
    string    实例类型。目前仅支持Cluster。
  flavors.[N].az_status.{*}
    string    规格所在az的状态，包含以下状态：
    
    - normal，在售
    - unsupported，暂不支持该规格
    - sellout，售罄。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
      "instance_mode": "Cluster",
      "ram": "16",
      "spec_code": "gaussdb.mysql.xlarge.x86.4",
      "type": "x86",
      "vcpus": "4",
      "version_name": "8.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
