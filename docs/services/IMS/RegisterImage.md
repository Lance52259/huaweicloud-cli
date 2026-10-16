# RegisterImage

该接口用于将镜像文件注册为云平台未初始化的私有镜像。
使用该接口注册镜像的具体步骤如下：
将镜像文件上传到OBS个人桶中。具体操作请参见《对象存储服务客户端指南（OBS Browser）》或《对象存储服务API参考》。
使用创建镜像元数据接口创建镜像元数据。调用成功后，保存该镜像的ID。创建镜像元数据请参考创建镜像元数据（OpenStack原生）。
根据2得到的镜像ID，使用注册镜像接口注册OBS桶中的镜像文件。
注册镜像接口作为异步接口，调用成功后，说明后台收到了注册请求。需要根据镜像ID查询该镜像状态验证镜像注册是否成功。当镜像状态变为“active”时，表示镜像注册成功。
如何查询异步任务，请参见异步任务查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`PUT /v1/cloudimages/{{image_id}}/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    path    镜像ID。
    image_id为用户调用创建镜像元数据接口所创建出来镜像的id，使用其他方式创建的镜像id会导致注册失败。
    注册接口调用成功后，请根据镜像id查询镜像的状态。镜像状态变为active表示镜像注册成功，详情请参见查询镜像详情（OpenStack原生）。
  --image_url
    required    string    body    源镜像的URL，格式：<bucket>:<file>
    image_url对应的镜像桶中的文件，镜像文件格式的取值范围为：ZVHD、QCOW2、VHD、RAW、VHDX、QED、VDI、QCOW、ZVHD2、VMDK。
```

## 请求示例

```bash
hcloud IMS RegisterImage --cli-profile=profileName --image_id=value --image_url=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": " b912fb4a4c464b568ecfca1071b21b10"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
