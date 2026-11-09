# AddVolumes

批量增加桌面磁盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/volumes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_volumes.[N].desktop_id
    optional    string    body    桌面Id。
  --desktop_volumes.[N].volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --desktop_volumes.[N].volumes.[N].kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --desktop_volumes.[N].volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --desktop_volumes.[N].volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --desktop_volumes.[N].volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace AddVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace AddVolumes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "desktop_volumes": [
      {
        "desktop_id": "string",
        "volumes": [
          {
            "iops": 0,
            "kms_id": "string",
            "size": 0,
            "throughput": 0,
            "type": "string"
          }
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace AddVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    增加磁盘任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "1792d3eb-35c6-4e99-8381-abfc8e02126b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
