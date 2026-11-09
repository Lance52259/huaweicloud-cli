# CreateMultiCloudClusters

创建多云集群。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/kubernetes/multi-cloud/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --kube_config
    required    string    body    kubeconfig文件
  --anp_proxy
    optional    string    body    Anp代理地址
  --certificate_expiration_date
    optional    integer    body    证书有效期结束时间
  --container_name
    optional    string    body    容器名称
  --current_expiration_date
    optional    integer    body    当前有效期结束时间
  --dns_config
    optional    string    body    自定义DNS配置，一个或多个IP地址，以分号分隔
  --dns_policy
    optional    string    body    DNS策略：
    - default：继承集群节点的域名解析配置
    - clusterfirst：查询集群内部的CoreDNS服务
    - clusterfirstwithhostnet：强制在hostNetwork网络模式下使用ClusterFirst策略
    - none：忽略集群的DNS策略，使用自定义DNS配置
  --hostguard_proxy
    optional    string    body    Hostguard代理地址
  --image_arch
    optional    string    body    镜像架构类型：
    - x86
    - arm
  --image_repo
    optional    string    body    镜像仓地址
  --image_repo_password
    optional    string    body    镜像仓密码
  --image_repo_type
    optional    string    body    **参数解释**
    镜像仓类型
    **约束限制**
    - harbor：Harbor镜像仓。
    - quay：Quay镜像仓。
    - jfrog：Jfrog镜像仓。
    - other：其他镜像仓。
    
    **取值范围**
    字符长度范围0-64
    **默认取值**
    不涉及
  --image_repo_username
    optional    string    body    镜像仓用户名
  --name
    optional    string    body    集群名称
  --organization
    optional    string    body    组织
  --provider
    optional    string    body    **参数解释**
    集群服务商
    **约束限制**
      - ali：阿里。
      - tencent：腾讯。
      - azure：微软。
      - aws：亚马逊。
      - self_built_hw：华为自建。
      - self_built_idc：IDC自建。
    
    **取值范围**
    字符长度范围0-64
    **默认取值**
    不涉及
  --server
    optional    string    body    集群apiserver地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateMultiCloudClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateMultiCloudClusters --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "anp_proxy": "10.10.10.10",
    "certificate_expiration_date": 1715356800000,
    "container_name": "pod",
    "current_expiration_date": 1715356800000,
    "dns_config": "10.10.10.10;20.20.20.20",
    "dns_policy": "default",
    "hostguard_proxy": "10.10.10.10",
    "image_arch": "x86",
    "image_repo": "harbor.com",
    "image_repo_password": 123456,
    "image_repo_type": "Other",
    "image_repo_username": "me",
    "kube_config": "apiVersion: v1\n clusters:\n - cluster:\n certificate-authority-data:\n server: https://0.0.0.0:6443\n name: kubernetes\n contexts:\n - context:\n cluster: kubernetes\n user: kubernetes-admin\n name: kubernetes-admin@kubernetes\n current-context: kubernetes-admin@kubernetes\n kind: Config\n",
    "name": "cluster1",
    "organization": "user",
    "provider": "tencent",
    "server": "https://0.0.0.0"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateMultiCloudClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_id
    string    集群id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "6f2b5593-7855-4dbd-aebe-4f736708b8db"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
