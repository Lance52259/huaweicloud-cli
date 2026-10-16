# RegisterCluster

集群注册接口。支持三方集群的注册和CCE导入集群的注册。

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clusters`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --apiVersion
    required    string    body    API版本信息。现版本仅为v1。
  --kind
    required    string    body    资源类型。注册集群必须填写为Cluster。
  --metadata.name
    required    string    body    CCE集群填写CCE集群名称，其他类型集群自定义
  --spec.category
    required    string    body    集群类别，填写需要与provider和type对应，具体请参见[集群类别与类型说明](ucs_api_0024.xml)。
  --spec.city
    required    string    body    所在城市代码，具体代码请参见[城市码](ucs_api_0023.xml)。仅支持中国城市，其他国家无需填写。
  --spec.country
    required    string    body    所在国家代码，具体代码请参见[国家码](ucs_api_0022.xml)。
  --spec.manageType
    required    string    body    集群管理类型信息。
    取值如下：
    - grouped：在舰队中纳管的集群
    - discrete：未加入舰队的集群
  --spec.provider
    required    string    body    供应商，填写需要与category和type对应，具体请参见[集群类别与类型说明](ucs_api_0024.xml)。
  --spec.type
    required    string    body    集群类型，填写需要与category和provider对应，具体请参见[集群类别与类型说明](ucs_api_0024.xml)。
  --metadata.annotations.{*}
    optional    string    body    集群annotations信息。
    附着集群必填一个kubeconfig字段，取值是kubeconfig文件的内容。kubeconfig文件获取方法请参见[获取KubeConfig文件](https://support.huaweicloud.com/usermanual-ucs/ucs_01_0138.html)
  --metadata.labels.{*}
    optional    string    body    标签信息。可为空，不为空时，必须满足kurbenetes label规范,最多可支持100个标签。
  --metadata.uid
    optional    string    body    集群ID信息，仅在注册CCE导入集群时使用，其他类型集群无需填写。
  --spec.clusterGroupID
    optional    string    body    容器舰队ID信息。
  --spec.projectID
    optional    string    body    项目ID信息。仅在CCE导入集群注册时使用。可通过[获取未注册到UCS的CCE集群](ListManagedClusters.xml)接口的projectID字段获取。
  --spec.region
    optional    string    body    地域信息。仅在CCE导入集群注册时使用。可通过[获取未注册到UCS的CCE集群](ListManagedClusters.xml)接口的region字段获取。
```

## 请求示例

1. 执行 `hcloud UCS RegisterCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS RegisterCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "labels": {
        "{*}": "value"
      },
      "name": "value",
      "uid": "value"
    },
    "spec": {
      "category": "value",
      "city": "value",
      "clusterGroupID": "value",
      "country": "value",
      "manageType": "value",
      "projectID": "value",
      "provider": "value",
      "region": "value",
      "type": "value"
    }
  }
}
```

```bash
hcloud UCS RegisterCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  uid
    string    集群ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "uid": "b0d1ecb5-7947-11ee-9467-0255ac1001bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
