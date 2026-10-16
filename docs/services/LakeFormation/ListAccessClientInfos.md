# ListAccessClientInfos

根据LakeFormation实例获取服务实例相关的接入客户端信息列表。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/access-clients`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --offset
    required    integer    query    分页查询时的偏移量。默认值为0。最小值为0，最大值为1000。
  --id
    optional    string    query    ID搜索。根据ID进行搜索。
  --limit
    optional    integer    query    分页一页显示数。默认值为10。最小值为1，最大值为1000。
  --name
    optional    string    query    名称关键字搜索。只能包含字母、数字、下划线和中划线，且最大长度为32个字符。
```

## 请求示例

1. 执行 `hcloud LakeFormation ListAccessClientInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListAccessClientInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud LakeFormation ListAccessClientInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_client_infos.[N].id
    string    客户端ID
  access_client_infos.[N].name
    string    客户端名称
  access_client_infos.[N].access_mode
    string    接入模式,SYSTEM,CUSTOM,AUTO
  access_client_infos.[N].status
    string    客户端状态,CREATING,RUNNING,DELETING,DELETED,CREATE_FAIL,DELETE_FAIL
  access_client_infos.[N].vpc_id
    string    VPC ID
  access_client_infos.[N].subnet_id
    string    子网ID
  access_client_infos.[N].access_connections.[N].vpcep_id
    string    虚拟私有云终端节点ID。在 接入管理-创建客户端-前往VPC创建-VPC终端节点 创建和查看。
  access_client_infos.[N].access_connections.[N].ip
    string    接入IP
  access_client_infos.[N].access_connections.[N].owner
    string    拥有者
  access_client_infos.[N].access_connections.[N].domain
    string    接入域名，通过IP接入访问Lakeformation API时，需在请求头中添加HOST参数并传入该域名。
  access_client_infos.[N].create_time
    string    实例创建时间戳
  total
    integer    接入客户端信息总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_client_infos": [
    {
      "access_connections": [
        {
          "domain": "xxxxxx.com",
          "ip": "10.1.0.1",
          "vpcep_id": "0612xxxxxxxxxxxxxxxxxxxxxxxxxxxxa8fb"
        },
        {
          "domain": "xxxxxx.com",
          "ip": "10.1.0.2",
          "vpcep_id": "0612xxxxxxxxxxxxxxxxxxxxxxxxxxxxa8fb"
        }
      ],
      "access_mode": "SYSTEM",
      "id": "gs23xxxxxxxxxxxxxxxxxxxxxxxxxxxxfgs2",
      "name": "lakeformation_client",
      "status": "RUNNING",
      "subnet_id": "d3fcxxxxxxxxxxxxxxxxxxxxxxxxxxxx8f1e",
      "vpc_id": "d3fcxxxxxxxxxxxxxxxxxxxxxxxxxxxx8f1e"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
