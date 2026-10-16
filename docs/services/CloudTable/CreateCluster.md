# CreateCluster

创建一个CloudTable集群。
使用接口前，您需要先获取如下资源信息。
- 通过VPC创建或查询VPC、子网
- 通过安全组创建或查询可用的security_group_id

本接口是一个同步接口，当创建CloudTable集群成功后会返回集群id。

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    语言类型
  --cluster.datastore.type
    required    string    body    集群数据库类型
  --cluster.datastore.version
    required    string    body    controller版本号，默认1.0.6
  --cluster.instance.availability_zone
    required    string    body    集群所在可用区的ID。
  --cluster.instance.cu_num
    required    integer    body    CloudTable集群计算单元节点数目，至少为2。
  --cluster.instance.nics.[N].net_id
    required    string    body    子网ID
  --cluster.instance.nics.[N].security_group_id
    required    string    body    安全组ID
  --cluster.instance.tsd_num
    required    integer    body    CloudTable集群TSD节点数目，至少为2。
  --cluster.name
    required    string    body    CloudTable集群的名称。
  --cluster.storage_type
    required    string    body    存储类型：
    - ULTRAHIGH：超高IO
    - COMMON：普通IO
  --cluster.vpc_id
    required    string    body    集群所在的（虚拟网络私有云）VPC。
  --cluster.auth_mode
    optional    string    body    是否开启IAM权限认证。
    - false：不开启
    - true：开启
  --cluster.enable_lemon
    optional    boolean    body    是否开启Lemon(目前已关闭该参数，填false即可)
    - false：不开启
    - true：开启
  --cluster.enable_openTSDB
    optional    boolean    body    是否开启OpenTSDB。
    - false：不开启
    - true：开启
  --cluster.instance.lemon_num
    optional    integer    body    CloudTable集群Lemon节点数目。
  --cluster.storage_size
    optional    integer    body    存储值的大小。
    
    取值范围: 1-[10240-1024*1024*1024]
```

## 请求示例

1. 执行 `hcloud CloudTable CreateCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudTable CreateCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster": {
      "auth_mode": "value",
      "datastore": {
        "type": "value",
        "version": "value"
      },
      "enable_lemon": true,
      "enable_openTSDB": true,
      "instance": {
        "availability_zone": "value",
        "cu_num": 1,
        "lemon_num": 1,
        "nics": [
          {
            "net_id": "value",
            "security_group_id": "value"
          }
        ],
        "tsd_num": 1
      },
      "name": "value",
      "storage_size": 1,
      "storage_type": "value",
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CloudTable CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_id
    string    集群唯一标识，新建集群的ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "e194bbd6-e1a4-4ab6-b6ea-3d75db6316da"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
