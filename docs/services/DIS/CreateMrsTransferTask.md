# CreateMrsTransferTask

本接口用于添加MRS转储任务。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST 02 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    已创建的通道名称。
  --destination_type
    required    string    body    转储任务类型。
    
    - OBS：转储到OBS
    - MRS：转储到MRS
    - DLI：转储到DLI
    - CLOUDTABLE：转储到CloudTable
    - DWS：转储到DWS
  --mrs_destination_descriptor.agency_name
    optional    string    body    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  --mrs_destination_descriptor.consumer_strategy
    optional    string    body    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  --mrs_destination_descriptor.deliver_time_interval
    optional    integer    body    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  --mrs_destination_descriptor.file_prefix
    optional    string    body    临时存储该通道数据的OBS桶下的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字、下划线和斜杠，最大长度为50个字符。
    
    默认配置为空。
  --mrs_destination_descriptor.hdfs_prefix_folder
    optional    string    body    在MRS集群HDFS中存储通道文件的自定义目录，多级目录可用"/"进行分隔。
    
    取值范围：0~50个字符。
    
    默认配置为空。
  --mrs_destination_descriptor.mrs_cluster_id
    optional    string    body    存储该通道数据的MRS集群ID。
  --mrs_destination_descriptor.mrs_cluster_name
    optional    string    body    存储该通道数据的MRS集群名称。
    
    说明：
    
    仅支持非Kerberos认证的MRS集群。
  --mrs_destination_descriptor.mrs_hdfs_path
    optional    string    body    存储该通道数据的MRS集群的HDFS路径。
  --mrs_destination_descriptor.obs_bucket_path
    optional    string    body    临时存储该通道数据的OBS桶名称。
  --mrs_destination_descriptor.retry_duration
    optional    string    body    用户数据转储失败的失效重试时间。重试时间超过该配置项配置的值，则将转储失败的数据备份至“OBS桶/
    file_prefix/mrs_error”目录下。
    
    取值范围：0~7200。
    
    单位：秒。
    
    默认配置为1800。
    
    配置为“0”表示DIS服务不会在转储失败时进行重试。
  --mrs_destination_descriptor.task_name
    optional    string    body    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DIS CreateMrsTransferTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS CreateMrsTransferTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "destination_type": "OBS",
    "mrs_destination_descriptor": {
      "agency_name": "string",
      "consumer_strategy": "LATEST",
      "deliver_time_interval": 0,
      "file_prefix": "string",
      "hdfs_prefix_folder": "string",
      "mrs_cluster_id": "string",
      "mrs_cluster_name": "string",
      "mrs_hdfs_path": "string",
      "obs_bucket_path": "string",
      "retry_duration": "string",
      "task_name": "string"
    }
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DIS CreateMrsTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
