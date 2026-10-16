# ListGraphs2

查询当前租户所有的图。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页资源数量的最大值，默认为10。
  --offset
    optional    integer    query    本次请求的起始位置，默认为0。
```

## 请求示例

```bash
hcloud GES ListGraphs2/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  graph_count
    integer    图总个数。请求失败时为空。
  graphs.[N].id
    string    图ID。
  graphs.[N].name
    string    图名称。
  graphs.[N].created_by
    string    图的创建人账号。
  graphs.[N].is_multi_az
    string    是否支持跨AZ高可用。
  graphs.[N].region_code
    string    域编码。
  graphs.[N].az_code
    string    可用区编码。
  graphs.[N].schema_path.[N].job_id
    string    导入OBS文件对应的jobId。
  graphs.[N].schema_path.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graphs.[N].schema_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graphs.[N].edgeset_path.[N].job_id
    string    导入OBS文件对应的jobId。
  graphs.[N].edgeset_path.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graphs.[N].edgeset_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graphs.[N].vertexset_path.[N].job_id
    string    导入OBS文件对应的jobId。
  graphs.[N].vertexset_path.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graphs.[N].vertexset_path.[N].status
    string    OBS文件导入状态。
    
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graphs.[N].edgeset_format
    string    边数据集文件格式。
  graphs.[N].edgeset_default_label
    string    边数据集文件默认Label。
  graphs.[N].vertexset_format
    string    点数据集文件格式。
  graphs.[N].vertexset_default_label
    string    点数据集文件默认Label。
  graphs.[N].data_store_version
    string    图版本。
  graphs.[N].sys_tags.[N]
    array<string>    企业项目信息，如果未指定则不开启，默认不开启。
  graphs.[N].status
    string    图的状态码。
    
    - 100：准备中
    - 200：运行中
    - 201：升级中
    - 202：导入中
    - 203：回滚中
    - 204：导出中
    - 205：清空中
    - 206：扩容准备中
    - 207：扩容中
    - 208：扩容回退中
    - 210：扩副本准备中
    - 211：扩副本中
    - 300：故障
    - 303：创建失败
    - 400：被删除
    - 800：已冻结
    - 900：停止
    - 901：停止中
    - 920：启动中
  graphs.[N].action_progress
    string    图创建进度百分比。
    > 只有图状态码为100时返回该字段。
  graphs.[N].graph_size_type_index
    string    图规模类型索引。
    
    - 0：一万边
    - 1：百万边
    - 2：千万边
    - 3：一亿边
    - 4：十亿边
    - 5：百亿边
    - 6：千亿边
    - 401：十亿增强边
  graphs.[N].vpc_id
    string    虚拟私有云ID。
  graphs.[N].subnet_id
    string    指定虚拟私有云下的子网ID。
  graphs.[N].security_group_id
    string    安全组ID。
  graphs.[N].replication
    integer    副本个数，默认为1。
  graphs.[N].created
    string    图创建时间。
  graphs.[N].updated
    string    图更新时间。
  graphs.[N].private_ip
    string    图实例私有网络访问浮动IP地址，通过该IP用户可以通过私有网络中已部署的弹性云服务器对图实例进行访问。
  graphs.[N].public_ip
    string    图实例公网访问地址，通过该IP用户可以从互联网对图实例进行访问。
  graphs.[N].arch
    string    图实例CPU架构类型，取值为x86_64和aarch64。
  graphs.[N].encrypted
    boolean    是否加密。默认值为“false”，默认不加密。
  graphs.[N].master_key_id
    string    用户主密钥ID。
  graphs.[N].master_key_name
    string    用户主密钥名称。
  graphs.[N].enable_rbac
    boolean    是否启用细粒度权限控制。
  graphs.[N].enable_full_text_index
    boolean    是否启用全文索引。
  graphs.[N].enable_hyg
    boolean    是否启用HyG，该参数只对千亿规格图生效。
  graphs.[N].traffic_ip_list.[N]
    array<string>    图实例私有网络访问物理地址列表。为了防止浮动IP切换造成业务闪断，我们推荐您通过轮询的方式使用物理IP访问图实例。
  graphs.[N].crypt_algorithm
    string    图实例加密算法，取值为：
    
    - generalCipher：国密算法
    - SMcompatible：商密算法（兼容国际）
  graphs.[N].enable_https
    boolean    是否开启安全模式，开启安全模式会对性能有较大影响
  graphs.[N].tags.[N].key
    string    标签key
  graphs.[N].tags.[N].value
    string    标签value
  graphs.[N].product_type
    string    图产品类型，取值为InMemory和Persistence，默认为InMemory，当graph_size_type_index取值为"6"时，默认为Persistence。
    
    - InMemory：内存版
    - Persistence：持久化版
  graphs.[N].vertex_id_type.id_type
    string    id类型，目前支持固定长度fixedLengthString和hash两种点ID类型。
    
    - fixedLengthString：固定长度String格式下，实际点ID直接用于内部存储与计算，用户需指定一长度，实际点ID不可超过此长度。长度过大，可能影响查询性能，建议用户根据数据集状态进行设置。
    
    - hash：哈希格式下，内部计算时将实际点ID转换成哈希码进行存储与计算，对实际点ID长度无限制，但是存在极低的概率(约10^(-43))出现点ID碰撞。若用户无法确定点ID的最大长度，建议选择哈希类型。
  graphs.[N].vertex_id_type.id_length
    integer    当id_type取值为fixedLengthString时必填，取值范围：1-128。
  graphs.[N].origin_graph_size_type_index
    string    图的初始规格。该参数从2.3.15版本后开始支持。
  graphs.[N].expand_time
    string    图扩副本的时间。
  graphs.[N].resize_time
    string    图扩容的时间。
  graphs.[N].enable_multi_label
    boolean    是否启用多标签。
  graphs.[N].capacity_ratio
    integer    图的容量倍率。只有持久化版百亿规格图支持该参数，该参数从2.3.18版本后开始支持。
  graphs.[N].sort_key_type
    string    图的sortKey类型，内存版图无此值。
  graphs.[N].enable_lts
    boolean    对接云服务LTS日志开启状态。
    
    - true：日志对接开启中。
    - false：日志对接关闭中。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "graph_count": 2,
  "graphs": [
    {
      "arch": "x86_64",
      "az_code": "cn-north-7c",
      "created": "2022-04-26T02:19:54",
      "created_by": "ei_ges_j00356469_01",
      "crypt_algorithm": "generalCipher",
      "data_store_version": "2.3.2",
      "edgeset_default_label": "",
      "edgeset_format": "",
      "enable_full_text_index": false,
      "enable_https": false,
      "enable_hyg": false,
      "enable_rbac": false,
      "encrypted": false,
      "graph_size_type_index": "0",
      "id": "146227d2-bfac-499a-97df-df475349e43d",
      "is_multi_az": "false",
      "master_key_id": "",
      "master_key_name": "",
      "name": "TenThousand_Charging",
      "private_ip": "192.168.0.228",
      "region_code": "cn-north-7",
      "replication": 1,
      "security_group_id": "7aa7c8c9-7443-4a01-abf5-8064b586f8f5",
      "status": "200",
      "subnet_id": "2b1755eb-d6d4-421f-88c0-cf6f0bc16801",
      "sys_tags": [
        "0"
      ],
      "traffic_ip_list": [
        "192.168.0.228"
      ],
      "vertexset_default_label": "",
      "vertexset_format": "",
      "vpc_id": "0ac6e3c3-2c9b-4296-84f7-6883cebc7b41"
    },
    {
      "az_code": "cn-north-7c",
      "created": "2022-04-26T02:10:52",
      "created_by": "ei_ges_j00356469_01",
      "crypt_algorithm": "generalCipher",
      "data_store_version": "2.0.1",
      "edgeset_default_label": "",
      "edgeset_format": "",
      "enable_full_text_index": false,
      "enable_https": false,
      "enable_hyg": false,
      "enable_rbac": false,
      "encrypted": false,
      "graph_size_type_index": "0",
      "id": "1172f16c-63c7-4746-89b0-78972eddf706",
      "is_multi_az": "false",
      "name": "GES_UI_2_0_1",
      "private_ip": "192.168.0.123",
      "region_code": "cn-north-7",
      "replication": 1,
      "security_group_id": "7aa7c8c9-7443-4a01-abf5-8064b586f8f5",
      "status": "900",
      "subnet_id": "2b1755eb-d6d4-421f-88c0-cf6f0bc16801",
      "sys_tags": [
        "0"
      ],
      "traffic_ip_list": [
        "192.168.0.123"
      ],
      "vertexset_default_label": "",
      "vertexset_format": "",
      "vpc_id": "0ac6e3c3-2c9b-4296-84f7-6883cebc7b41"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7006",
  "error_msg": "An internal error occurs in the underlying service of the graph engine."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
