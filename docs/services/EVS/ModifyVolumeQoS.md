# ModifyVolumeQoS

调整云硬盘的iops或者吞吐量。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`PUT /v5/{{project_id}}/cloudvolumes/{{volume_id}}/qos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID。
  --qos_modify.iops
    required    integer    body    修改后的云硬盘iops，只支持GPSSD2、ESSD2类型的云硬盘。
    
    说明：
    了解GPSSD2、ESSD2类型的iops大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --qos_modify.throughput
    optional    integer    body    修改后的云硬盘吞吐量，单位是MiB/s，GPSSD2类型云盘必须填写，其他类型不能填写。
    
    说明：
    了解GPSSD2类型的吞吐量大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
```

## 请求示例

```bash
hcloud EVS ModifyVolumeQoS --cli-profile=profileName --project_id=value --volume_id=value --qos_modify.iops=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXXX",
    "message": "XXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
