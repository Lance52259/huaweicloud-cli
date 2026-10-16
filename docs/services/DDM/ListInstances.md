# ListInstances

查询DDM实例列表。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是10。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    DDM实例ID。
  instances.[N].status
    string    DDM实例状态。
  instances.[N].name
    string    创建的实例名称。
  instances.[N].created
    string    创建时间，格式为yyyy-mm-dd Thh:mm:ssZ。
    
    其中，T指定某个时间的开始；Z指示 UTC 时间。
  instances.[N].updated
    string    更新时间，格式与“created”完全相同。
  instances.[N].available_zone
    string    可用区名称
  instances.[N].vpc_id
    string    虚拟私有云的ID。
  instances.[N].subnet_id
    string    子网ID。
  instances.[N].security_group_id
    string    安全组ID。
  instances.[N].node_count
    integer    节点数量。
  instances.[N].access_ip
    string    DDM实例访问地址。
  instances.[N].access_port
    string    DDM实例访问端口。
  instances.[N].core_count
    string    cpu个数。
  instances.[N].ram_capacity
    string    内存大小，单位为G。
  instances.[N].error_msg
    string    响应信息，若无异常信息则不返回该参数
  instances.[N].node_status
    string    节点状态。
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].project_id
    string    租户在某一region下的project ID。
  instances.[N].engine_version
    string    引擎版本号（Core实例版本号）。
  instances.[N].order_id
    string    包周期的实例，有订单id。
  instances.[N].enable_ssl
    boolean    是否开启SSL。
  instances.[N].flavor_ref
    string    规格码。
  instance_num
    integer    租户下的DDM实例个数
  page_no
    integer    当前页码
  page_size
    integer    当前页码的数据条数
  total_record
    integer    总条数
  total_page
    integer    总页数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_num": 26,
  "instances": [
    {
      "access_ip": "192.168.23.143",
      "access_port": "5066",
      "available_zone": "az1xahz",
      "core_count": "2",
      "created": "2021-12-14T07:46:22+0000",
      "enable_ssl": false,
      "engine_version": "3.0.8",
      "enterprise_project_id": "0",
      "flavor_ref": "ddm.c6.large.x",
      "id": "73f27bb0b26d4a79a9b0c58a4c700c4fin09",
      "name": "ddm-36c7",
      "node_count": 1,
      "node_status": "RUNNING",
      "project_id": "055d9f4ee780d4d42f96c01c1bc3c50c",
      "ram_capacity": "4",
      "security_group_id": "fbdff89d-32fe-45a4-832b-115ac4bfaac9",
      "status": "RUNNING",
      "subnet_id": "20c2d83c-755b-42a2-846a-4688eb35d1a7",
      "updated": "2021-12-14T10:11:22+0000",
      "vpc_id": "1d9441c5-1a4b-431d-9edb-bf3564a83e74"
    }
  ],
  "page_no": 3,
  "page_size": 1,
  "total_page": 26,
  "total_record": 26
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
