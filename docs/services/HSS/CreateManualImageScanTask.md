# CreateManualImageScanTask

创建扫描任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/image-scan/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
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
  --global_image_type
    optional    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像。
    - registry：仓库镜像。
    
    **默认取值**:
    registry
  --image_info.[N].id
    optional    integer    body    id
  --image_info.[N].image_digest
    optional    string    body    镜像digest
  --image_info.[N].image_id
    optional    string    body    image id
  --image_info.[N].image_name
    optional    string    body    镜像名称
  --image_info.[N].image_version
    optional    string    body    镜像版本
  --image_info.[N].instance_id
    optional    string    body    企业实例ID
  --image_info.[N].instance_url
    optional    string    body    下载企业镜像URL
  --image_info.[N].namespace
    optional    string    body    命名空间
  --image_info.[N].registry_id
    optional    string    body    镜像仓库ID
  --image_info.[N].registry_name
    optional    string    body    镜像仓库名称
  --image_info.[N].registry_type
    optional    string    body    **参数解释**:
    镜像仓库类型
    **约束限制**:
    不涉及
    **取值范围**:
    - SwrPrivate：swr私有。
    - SwrShared：swr共享。
    - SwrEnterprise：swr企业。
    - Harbor：harbor仓库。
    - Jfrog：jfrog仓库。
    - Other：其他仓库。
    - Local：本地镜像
    
    **默认取值**:
    不涉及
  --is_all
    optional    boolean    body    **参数解释**:
    扫描全部镜像
    **约束限制**:
    不涉及
    **取值范围**:
    - true：扫描全部镜像。支持全部镜像扫描或者指定镜像仓类型扫描，若为指定镜像仓类型扫描，需要填写query_info的image_type类型。
    - false：指定镜像扫描,需要填写详细的镜像信息image_info字段。
    
    **默认取值**:
    不涉及
  --query_info.app_name
    optional    string    body    **参数解释**:
    软件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位。
    
    **默认取值**:
    不涉及
  --query_info.cluster_id
    optional    string    body    **参数解释**:
    集群id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位。
    
    **默认取值**:
    不涉及
  --query_info.container_id
    optional    string    body    **参数解释**:
    容器id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位。
    
    **默认取值**:
    不涉及
  --query_info.container_name
    optional    string    body    **参数解释**:
    容器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位。
    
    **默认取值**:
    不涉及
  --query_info.end_latest_scan_time
    optional    integer    body    **参数解释**:
    最近一次扫描完成时间结束日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    0-9223372036854775807。
    
    **默认取值**:
    不涉及
  --query_info.end_latest_update_time
    optional    integer    body    **参数解释**:
    创建时间结束日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    0-9223372036854775807。
    
    **默认取值**:
    不涉及
  --query_info.has_vul
    optional    boolean    body    **参数解释**:
    是否存在软件漏洞
    **约束限制**:
    不涉及
    **取值范围**:
    - true：存在软件漏洞。
    - false：不存在软件漏洞。
    
    **默认取值**:
    不涉及
  --query_info.host_id
    optional    string    body    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位。
    
    **默认取值**:
    不涉及
  --query_info.host_name
    optional    string    body    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位。
    
    **默认取值**:
    不涉及
  --query_info.image_name
    optional    string    body    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位。
    
    **默认取值**:
    不涉及
  --query_info.image_size
    optional    integer    body    **参数解释**:
    镜像大小
    **约束限制**:
    不涉及
    **取值范围**:
    0-9223372036854775807。
    
    **默认取值**:
    不涉及
  --query_info.image_type
    optional    string    body    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image：SWR私有镜像仓库。
    - shared_image：SWR共享镜像仓库。
    - instance_image：SWR企业仓库。
    - harbor：harbor仓库。
    - jfrog：jfrog仓库。
    
    **默认取值**:
    不涉及
  --query_info.image_version
    optional    string    body    **参数解释**:
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位。
    
    **默认取值**:
    不涉及
  --query_info.local_image_type
    optional    string    body    **参数解释**:
    本地镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - swr_image：swr镜像。
    - other_image：其他镜像。
    
    **默认取值**:
    不涉及
  --query_info.namespace
    optional    string    body    **参数解释**:
    组织名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位。
    
    **默认取值**:
    不涉及
  --query_info.pod_id
    optional    string    body    **参数解释**:
    pod id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位。
    
    **默认取值**:
    不涉及
  --query_info.pod_name
    optional    string    body    **参数解释**:
    pod 名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位。
    
    **默认取值**:
    不涉及
  --query_info.private_ip
    optional    string    body    **参数解释**:
    私有IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位。
    
    **默认取值**:
    不涉及
  --query_info.public_ip
    optional    string    body    **参数解释**:
    服务器公网IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位。
    
    **默认取值**:
    不涉及
  --query_info.scan_status
    optional    string    body    **参数解释**:
    扫描状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unscan：未扫描
    - success：扫描完成
    - scanning：扫描中
    - failed：扫描失败
    - download_failed：下载失败
    - image_oversized：镜像超大
    
    **默认取值**:
    不涉及
  --query_info.start_latest_scan_time
    optional    integer    body    **参数解释**:
    最近一次扫描完成时间开始日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    0-9223372036854775807。
    
    **默认取值**:
    不涉及
  --query_info.start_latest_update_time
    optional    integer    body    **参数解释**:
    创建时间开始日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    0-9223372036854775807。
    
    **默认取值**:
    不涉及
  --rate_limit
    optional    integer    body    **参数解释**:
    三方镜像仓扫描限速,其他镜像仓不生效 单位：个/h
    **约束限制**:
    不涉及
    **取值范围**:
    0-1000，0表示不限制。
    
    **默认取值**:
    不涉及
  --scan_scope
    optional    integer    body    **参数解释**:
    扫描风险类型
    **约束限制**:
    不涉及
    **取值范围**:
    - 0：none。
    - 0x7fffffff：全部。
    - 0x000f0000：漏洞。
    - 0x0000f000：基线检查。
    - 0x00000f00：恶意文件。
    - 0x000000f0：敏感信息。
    - 0x0000000f：软件合规。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateManualImageScanTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateManualImageScanTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_info": [
      {
        "id": 0,
        "image_digest": "string",
        "image_id": "string",
        "image_name": "image_name",
        "image_version": "image_version",
        "instance_id": "string",
        "instance_url": "string",
        "namespace": "namespace",
        "registry_id": "registry_id",
        "registry_name": "registry_name",
        "registry_type": "Harbor"
      }
    ],
    "is_all": true,
    "query_info": {
      "app_name": "string",
      "cluster_id": "string",
      "container_id": "string",
      "container_name": "string",
      "end_latest_scan_time": 0,
      "end_latest_update_time": 0,
      "has_vul": true,
      "host_id": "string",
      "host_name": "string",
      "image_name": "string",
      "image_size": 0,
      "image_type": "string",
      "image_version": "string",
      "local_image_type": "string",
      "namespace": "string",
      "pod_id": "string",
      "pod_name": "string",
      "private_ip": "string",
      "public_ip": "string",
      "scan_status": "string",
      "start_latest_scan_time": 0,
      "start_latest_update_time": 0
    },
    "rate_limit": 0,
    "scan_scope": 16777215
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "global_image_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateManualImageScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
