# CreateManualImageScanTask

创建扫描任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/image-scan/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud HSS CreateManualImageScanTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateManualImageScanTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image_info": [
      {
        "id": 1,
        "image_digest": "value",
        "image_id": "value",
        "image_name": "value",
        "image_version": "value",
        "instance_id": "value",
        "instance_url": "value",
        "namespace": "value",
        "registry_id": "value",
        "registry_name": "value",
        "registry_type": "value"
      }
    ],
    "is_all": true,
    "query_info": {
      "app_name": "value",
      "cluster_id": "value",
      "container_id": "value",
      "container_name": "value",
      "end_latest_scan_time": 1,
      "end_latest_update_time": 1,
      "has_vul": true,
      "host_id": "value",
      "host_name": "value",
      "image_name": "value",
      "image_size": 1,
      "image_type": "value",
      "image_version": "value",
      "local_image_type": "value",
      "namespace": "value",
      "pod_id": "value",
      "pod_name": "value",
      "private_ip": "value",
      "public_ip": "value",
      "scan_status": "value",
      "start_latest_scan_time": 1,
      "start_latest_update_time": 1
    },
    "rate_limit": 1,
    "scan_scope": 1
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

```bash
hcloud HSS CreateManualImageScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
