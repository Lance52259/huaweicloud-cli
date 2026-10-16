# ShowAccessClient

根据ID获取服务接入客户端详情

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/access-clients/{{client_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --client_id
    required    string    path    客户端ID。创建客户端时自动生成。
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
```

## 请求示例

```bash
hcloud LakeFormation ShowAccessClient --cli-profile=profileName --project_id=value --client_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    客户端ID
  name
    string    客户端名称
  access_mode
    string    接入模式,SYSTEM,CUSTOM,AUTO
  status
    string    客户端状态,CREATING,RUNNING,DELETING,DELETED,CREATE_FAIL,DELETE_FAIL
  vpc_id
    string    VPC ID
  subnet_id
    string    子网ID
  access_connections.[N].vpcep_id
    string    虚拟私有云终端节点ID。在 接入管理-创建客户端-前往VPC创建-VPC终端节点 创建和查看。
  access_connections.[N].ip
    string    接入IP
  access_connections.[N].owner
    string    拥有者
  access_connections.[N].domain
    string    接入域名，通过IP接入访问Lakeformation API时，需在请求头中添加HOST参数并传入该域名。
  create_time
    string    实例创建时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_connections": [
    {
      "vpcep_id": "0612xxxxxxxxxxxxxxxxxxxxxxxxxxxxa8fb"
    }
  ],
  "access_mode": "SYSTEM",
  "create_time": "2023-05-30T01:22:44.100Z",
  "id": "gs23xxxxxxxxxxxxxxxxxxxxxxxxxxxxfgs2",
  "name": "lakeformation_client",
  "status": "RUNNING",
  "subnet_id": "d3fcxxxxxxxxxxxxxxxxxxxxxxxxxxxx8f1e",
  "vpc_id": "d3fcxxxxxxxxxxxxxxxxxxxxxxxxxxxx8f1e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
