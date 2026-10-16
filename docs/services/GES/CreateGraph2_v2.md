# CreateGraph2

创建一个图。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph.crypt_algorithm
    required    string    body    图实例加密算法，取值为：
    
    - generalCipher：国密算法
    - SMcompatible：商密算法（兼容国际）
  --graph.enable_https
    required    boolean    body    是否开启安全模式，开启安全模式会对性能有较大影响
  --graph.graph_size_type_index
    required    string    body    图规模类型索引。
    
    - 0：一万边
    - 1：百万边
    - 2：千万边
    - 3：一亿边
    - 4：十亿边
    - 5：百亿边
    - 6：千亿边
    - 401：十亿增强边
  --graph.name
    required    string    body    图名称（输入长度在4位到50位之间，必须以字母开头，可以包含字母、数字或者下划线，不能包含其他的特殊字符）。
  --graph.security_group_id
    required    string    body    安全组ID。
  --graph.subnet_id
    required    string    body    指定虚拟私有云下的子网ID。
  --graph.vpc_id
    required    string    body    虚拟私有云ID。
  --graph.arch
    optional    string    body    图实例CPU架构类型，取值为x86_64和aarch64。默认取x86_64。
    
    - x86_64：X64 64位架构。
    - aarch64：ARM 64位架构。
  --graph.capacity_ratio
    optional    integer    body    图的容量倍率。该参数只有持久化版百亿规格图支持，且从2.3.18版本后开始支持。
  --graph.enable_full_text_index
    optional    boolean    body    创建的图是否开启全文索引控制，默认不启用，值为false。
    如果设置为true，十亿增强版-规格版图支持全文索引，创建图时会创建云搜索服务集群。
    > 开启全文索引功能。如果CSS服务已经部署，图实例会自动创建CSS集群，图创建时间较长。如果CSS服务没有部署则图创建失败。
  --graph.enable_hyg
    optional    boolean    body    该参数只对千亿规格图生效。
  --graph.enable_multi_az
    optional    boolean    body    创建的图是否支持跨可用区（AZ），默认值是false，如果设置为true，系统将会把图中的ECS建在两个可用区中。
    
    如果创建图时，不加该参数，则会将图中的ECS都建在一个可用区中。
  --graph.enable_multi_label
    optional    boolean    body    是否启用多标签
  --graph.enable_rbac
    optional    boolean    body    创建的图是否启用细粒度权限控制，默认不启用，值为false。如果设置为true，创建的图所有用户都没有权限，需要调用业务面细粒度权限控制API进行授权操作才可以访问图。
  --graph.encryption.enable
    optional    boolean    body    是否启动加密特性。取值为“true”或者“false”。默认为“false”。
  --graph.encryption.master_key_id
    optional    string    body    与建图对应的project下，华为云数据加密服务创建的用户主密钥ID。
  --graph.is_dynamic_graph
    optional    boolean    body    是否为动态图
  --graph.lts_operation_trace.audit_log_group_name
    optional    string    body    LTS日志组名称。
  --graph.lts_operation_trace.enable_audit
    optional    boolean    body    是否开启图审计，默认“false”。
  --graph.product_type
    optional    string    body    图产品类型，取值为InMemory和Persistence，默认为InMemory，当graph_size_type_index取值为"6"时，默认为Persistence。
    
    - InMemory：内存版
    - Persistence：持久化版
  --graph.public_ip.eip_id
    optional    string    body    弹性IP的id，当publicBindType设置为bind_existing时，该值为用户某个已创建但尚未绑定的EIP的ID；当publicBindType设置为auto_assign时，该值设置为空。
  --graph.public_ip.public_bind_type
    optional    string    body    弹性IP绑定类型，取值如下。
    
    - auto_assign：自动绑定。
    - bind_existing：使用已有。
  --graph.sort_key_type
    optional    string    body    持久化版图数据的sortKey的类型，通过配置不同SortKey的值来区分重复边（源点，终点，Label三者都相同的边），仅持久化图需要填写。取值为：
    - int：整型
    - string：字节长度小于等于40的字符串
    - varString：不限长度字符串，过长会影响读写性能，建议长度控制在1K字节以内，最大不要超过2K字节
  --graph.sys_tags.[N].key
    optional    string    body    企业项目的key填：_sys_enterprise_project_id。
  --graph.sys_tags.[N].value
    optional    string    body    企业项目的id。可以从企业项目获取。
  --graph.tags.[N].key
    optional    string    body    标签key
  --graph.tags.[N].value
    optional    string    body    标签value
  --graph.vertex_id_type.id_length
    optional    integer    body    当id_type取值为fixedLengthString时必填，取值范围：1-128。
  --graph.vertex_id_type.id_type
    optional    string    body    id类型，目前支持固定长度fixedLengthString和hash。
    
    - fixedLengthString：固定长度String格式下，实际点ID直接用于内部存储与计算，用户需指定一长度，实际点ID不可超过此长度。长度过大，可能影响查询性能，建议用户根据数据集状态进行设置。
    
    - hash：哈希格式下，内部计算时将实际点ID转换成哈希码进行存储与计算，对实际点ID长度无限制，但是存在极低的概率(约10^(-43))出现点ID碰撞。若用户无法确定点ID的最大长度，建议选择哈希类型。
```

## 请求示例

1. 执行 `hcloud GES CreateGraph2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES CreateGraph2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "graph": {
      "arch": "value",
      "capacity_ratio": 1,
      "crypt_algorithm": "value",
      "enable_full_text_index": true,
      "enable_https": true,
      "enable_hyg": true,
      "enable_multi_az": true,
      "enable_multi_label": true,
      "enable_rbac": true,
      "encryption": {
        "enable": true,
        "master_key_id": "value"
      },
      "graph_size_type_index": "value",
      "is_dynamic_graph": true,
      "lts_operation_trace": {
        "audit_log_group_name": "value",
        "enable_audit": true
      },
      "name": "value",
      "product_type": "value",
      "public_ip": {
        "eip_id": "value",
        "public_bind_type": "value"
      },
      "security_group_id": "value",
      "sort_key_type": "value",
      "subnet_id": "value",
      "sys_tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "vertex_id_type": {
        "id_length": 1,
        "id_type": "value"
      },
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GES CreateGraph2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    图ID。
  name
    string    图名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "f1529b88-c958-493e-8452-fccfe932cde1",
  "name": "demo"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7016",
  "error_msg": "The parameter [subnetId] is not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
