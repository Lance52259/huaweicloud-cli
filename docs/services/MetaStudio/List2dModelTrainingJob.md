# List2dModelTrainingJob

该接口用于查询分身数字人模型训练任务列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-training-manage/user/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --batch_name
    optional    string    query    任务批次名称。
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --is_flexus
    optional    boolean    query    是否是flexus任务
  --is_live_copy
    optional    boolean    query    是否是直播间复刻任务
  --is_ondemand_resource
    optional    boolean    query    是否测试版
  --job_id
    optional    string    query    任务ID。
  --limit
    optional    integer    query    每页显示的条目数量。
  --model_resolution
    optional    string    query    模型分辨率
  --name
    optional    string    query    分身数字人模型名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --query_project_id
    optional    string    query    查询租户id。
  --sort_dir
    optional    string    query    排序方式。
    * asc：升序
    * desc：降序
    
    默认asc升序。
  --sort_key
    optional    string    query    排序字段，支持的排序方式有：
    - 按创建时间排序：create_time
    - 按更新时间排序：update_time
    - 按资产排序：asset_order
  --state
    optional    string    query    任务状态，默认所有状态。
    
    可多个状态查询，使用英文逗号分隔。
    
    如state=CREATING,PUBLISHED
  --tag
    optional    string    query    任务标签。
  --train_location
    optional    string    query    训练region
  --update_since
    optional    string    query    过滤更新时间>=输入时间的记录。
  --update_until
    optional    string    query    过滤更新时间>=输入时间的记录。
```

## 请求示例

1. 执行 `hcloud MetaStudio List2dModelTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio List2dModelTrainingJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "batch_name": "value",
    "create_since": "value",
    "create_until": "value",
    "is_flexus": true,
    "is_live_copy": true,
    "is_ondemand_resource": true,
    "job_id": "value",
    "limit": 1,
    "model_resolution": "value",
    "name": "value",
    "offset": 1,
    "query_project_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "state": "value",
    "tag": "value",
    "train_location": "value",
    "update_since": "value",
    "update_until": "value"
  }
}
```

```bash
hcloud MetaStudio List2dModelTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    分身数字人模型训练任务数量。
  jobs.[N].job_id
    string    任务ID。
  jobs.[N].name
    string    分身数字人模型名称。该名称会作为资产库中分身数字人模型资产名称。
  jobs.[N].state
    string    任务的状态。
    
    与MetaStudio Console上用户看到的状态映射关系如下：
    
    - 待提交
      * WAIT_FILE_UPLOAD: 待上传文件
    
    - 系统审核中
      * AUTO_VERIFYING: 自动审核中
      * MANUAL_VERIFYING: 人工审核中
    
    - 系统审核未通过
      * AUTO_VERIFY_FAILED: 自动审核失败
      * MANUAL_VERIFY_FAILED: 人工审核失败
    
    - 算法训练中
      > 算法训练中的状态仅管理员需要处理，普通用户仅需要显示“算法训练中”即可。
      * MANUAL_VERIFY_SUCCESS: 审核通过，等待预处理资源
      * WAIT_TRAINING_DATA_PREPROCESS: 等待训练数据预处理
      * TRAINING_DATA_PREPROCESSING: 训练数据预处理中
      * TRAINING_DATA_PREPROCESS_FAILED: 训练数据预处理失败
      * TRAINING_DATA_PREPROCESS_SUCCESS: 训练数据预处理完成，等待训练资源中
      * TRAINING: 训练中
      * TRAIN_FAILED: 训练失败
      * TRAIN_SUCCESS: 训练完成，等待预处理资源
      * INFERENCE_DATA_PREPROCESSING: 推理数据预处理中
      * INFERENCE_DATA_PREPROCESS_FAILED: 推理数据预处理失败
      * WAIT_MAIN_FILE_UPLOAD: 等待主文件上传
      * MANUAL_STOP_INFERENCE_DATA_PREPROCESS: 人工中止推理预处理
      * MANUAL_STOP_TRAIN: 人工中止训练
      * MANUAL_STOP_TRAINING_DATA_PREPROCESS: 人工中止训练预处理
      * WAIT_ADMIN_CONFIRM: 等待管理员审核
      * WAIT_COMPILE: 等待转编译
      * COMPILING: 转编译中
      * COMPILE_FAILED: 转编译失败
      * WAIT_GENERATE_ACTION: 等待原子动作生成
      * WAIT_ARRANGE: 等待编排
      * ACTION_GENERATE_DATA_PROCESSING: 原子动作生成中
      * MANUAL_STOP_ACTION_GENERATE_DATA_PROCESSING: 人工中止动作生成
      * MANUAL_STOP_ACTION_GENERATE_ORI_PROCESSING: 人工中止动作编排
      * ACTION_GENERATE_ORI_PROCESSING: 动作编排中
      * ACTION_GENERATE_DATA_FAILED: 动作生成失败
      * ACTION_GENERATE_ORI_FAILED: 生成动作编排资产失败
      * ACTION_GENERATE_ORI_SUCCESS: 动作编排成功
      * GENERATE_ACTION_PREPROCESS_FAILED: 生成动作编排原子动作失败
      * WAIT_ADMIN_CALIBRATION: 等待管理员确认动作信息
      * WAIT_ASSET_SYNC: 等待资产同步
      * WAIT_GENERATE_ACTION_MARK 等待动作标定
      * ACTION_MARKING: 动作标定生成
    - 待用户审核，仅NA白名单用户有该状态
      * WAIT_USER_CONFIRM: 等待用户确认训练效果
    
    - 用户驳回，仅NA白名单用户有该状态
      * JOB_REJECT: 驳回任务
    
    - 已完成
      * JOB_SUCCESS: 训练任务完成（普通用户任务的完成状态，此时用户已经可以使用模型）
      * JOB_FINISH: 任务结束，是最终状态，不支持修改此状态(NA用户任务的完成状态，并且此状态表明模型效果已通过用户的验收)
    
    - 挂起，仅NA白名单用户有该状态
      * JOB_PENDING: 挂起任务
    
     * WAIT_TEST_VIDEO_CHECK: 等待进行测试视频推理任务
     * TEST_VIDEO_CHECK_PROCESSING：测试视频推理质量检测中
     * TEST_VIDEO_CHECK_SUCCESS：测试视频推理质量检测通过
     * TEST_VIDEO_CHECK_FAILED：测试视频推理质量检测未通过
     * VIDEO_ANALYZE_PROCESSING：视频检测中
     * VIDEO_ANALYZE_SUCCESS：视频检测通过
     * VIDEO_ANALYZE_FAILED：视频检测未通过
     * ACTION_MARKING：动作标定中
     * ACTION_MARK_SUCCESS：动作标定成功
     * ACTION_MARK_FAILED：动作标定失败
     * ACTION_MARK_UPLOADED：动作标定文件上传成功
     * MANUL_STOP_ACTION_MARK：中止动作标定
  jobs.[N].asset_id
    string    模型资产ID。
  jobs.[N].project_id
    string    模型资产所属项目ID。
  jobs.[N].cover_download_url
    string    分身数字人模型封面下载URL。URL有效期24小时。
  jobs.[N].last_update_time
    string    用户最近一次更新任务的时间（包括租户创建或者重新提交），格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”
  jobs.[N].create_time
    string    创建时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”
  jobs.[N].contact
    string    分身数字人训练任务创建者的手机号。
  jobs.[N].batch_name
    string    分身数字人训练任务的批次名称。
  jobs.[N].tags.[N]
    array<string>    分身数字人训练任务标签。
  jobs.[N].model_version
    string    分身数字人模型版本。默认是V3.2版本模型。
    * V3.2：V3.2版本模型
    * V3.3: 极速版flexus用的训练模型
    > * V3和V2版本已废弃不用
  jobs.[N].matting_type
    string    抠图类型。默认是AI。
    * AI：AI抠图
    * MANUAL：人工抠图
  jobs.[N].model_resolution
    string    分身数字人模型分辨率。默认是1080P。
    * 1080P：1080P。支持1080P及720P的视频输出。
    * 4K：4K。支持4K、1080P及720P的视频输出。
  jobs.[N].app_user_id
    string    自定义用户id（如创建任务时设置了X-App-UserId则会携带）。
  jobs.[N].is_flexus
    boolean    是否是基础版的形象训练
  jobs.[N].is_live_copy
    boolean    是否是直播间复刻任务
  jobs.[N].is_fast_flexus
    boolean    是否极速版flexus
  jobs.[N].is_only_human_model
    boolean    是否只训练形象模型，不训练声音模型。仅Flexus版本时有效，默认false。
  jobs.[N].optional_training_location.[N]
    array<string>    可选训练region
  jobs.[N].is_background_replacement
    boolean    分身数字人是否需要背景替换。需要背景替换的分身数字人训练视频需要绿幕拍摄。
  jobs.[N].is_ondemand_resource
    boolean    是否按需任务
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 101,
  "jobs": [
    {
      "contact": "1**********",
      "cover_download_url": "https://example.com/646682facddb4912976f19a4d61c6a91_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-12-08T08:30:56Z",
      "job_id": "646682facddb4912976f19a4d61c6a91",
      "last_update_time": "2023-12-09T07:38:09Z",
      "matting_type": "AI",
      "model_version": "V3.2",
      "name": "名字1",
      "project_id": "***",
      "state": "TRAINING",
      "tags": []
    },
    {
      "contact": "1**********",
      "cover_download_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-12-09T07:31:37Z",
      "job_id": "efc5300ecdba4ea48d1ff13a9d907bc0",
      "last_update_time": "2023-12-09T07:32:46Z",
      "matting_type": "AI",
      "model_version": "V3",
      "name": "名字2",
      "project_id": "***",
      "state": "MANUAL_VERIFYING"
    },
    {
      "contact": "1**********",
      "cover_download_url": "https://example.com/7889dfd55bf14834a35e78c7f0aa0516_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-12-08T08:34:12Z",
      "job_id": "7889dfd55bf14834a35e78c7f0aa0516",
      "last_update_time": "2023-12-09T07:09:02Z",
      "matting_type": "AI",
      "model_version": "V3.2",
      "name": "名字3",
      "project_id": "***",
      "state": "INFERENCE_DATA_PREPROCESS_FAILED",
      "tags": []
    },
    {
      "contact": "1**********",
      "cover_download_url": "https://example.com/222509ed63c2498599f519d5ec7ef462_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-12-08T08:33:24Z",
      "job_id": "222509ed63c2498599f519d5ec7ef462",
      "last_update_time": "2023-12-09T07:08:21Z",
      "matting_type": "AI",
      "model_version": "V3.2",
      "name": "名字4",
      "project_id": "***",
      "state": "TRAINING_DATA_PREPROCESS_SUCCESS",
      "tags": []
    },
    {
      "contact": "1**********",
      "cover_download_url": "https://example.com/dd4a596edc2c44dd881b5e9eff485e21_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-12-08T08:29:25Z",
      "job_id": "dd4a596edc2c44dd881b5e9eff485e21",
      "last_update_time": "2023-12-09T02:12:01Z",
      "matting_type": "AI",
      "model_version": "V3.2",
      "name": "名字5",
      "project_id": "***",
      "state": "TRAINING_DATA_PREPROCESS_SUCCESS"
    },
    {
      "asset_id": "3174263c6199e0a10d83a257b272ac71",
      "contact": "1**********",
      "cover_download_url": "https://example.com/bf46c9f335b14e84bd028f6acb52686b_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-11-29T09:39:25Z",
      "job_id": "bf46c9f335b14e84bd028f6acb52686b",
      "last_update_time": "2023-12-08T08:37:39Z",
      "matting_type": "AI",
      "model_version": "V3",
      "name": "名字6",
      "project_id": "***",
      "state": "JOB_FINISH"
    },
    {
      "asset_id": "22741ee4bc4130282835bdc2a4b4ac79",
      "batch_name": "234",
      "contact": "15312090046",
      "cover_download_url": "https://example.com/2f96ddd4fdda40af977c1b1d3b6adca8_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-10-19T01:13:24Z",
      "job_id": "2f96ddd4fdda40af977c1b1d3b6adca8",
      "last_update_time": "2023-12-08T07:26:53Z",
      "matting_type": "AI",
      "model_version": "V3",
      "name": "名字7",
      "project_id": "***",
      "state": "INFERENCE_DATA_PREPROCESS_FAILED"
    },
    {
      "asset_id": "d36e8df774ae88315911724d4467cb6d",
      "contact": "1**********",
      "cover_download_url": "https://example.com/e477dcf363234b2f8aa2aad4d8bad46b_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-11-27T06:39:46Z",
      "job_id": "e477dcf363234b2f8aa2aad4d8bad46b",
      "last_update_time": "2023-12-08T01:58:52Z",
      "matting_type": "AI",
      "model_version": "V3.2",
      "name": "名字8",
      "project_id": "***",
      "state": "INFERENCE_DATA_PREPROCESS_FAILED"
    },
    {
      "asset_id": "5ff8e2893ffa8ef848050260eb08faa9",
      "contact": "1**********",
      "cover_download_url": "https://example.com/d8ca20175d5b4ae6b0056c62e4553d36_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-11-06T13:51:09Z",
      "job_id": "d8ca20175d5b4ae6b0056c62e4553d36",
      "last_update_time": "2023-12-04T05:39:24Z",
      "matting_type": "AI",
      "model_version": "V3.2",
      "name": "名字9",
      "project_id": "***",
      "state": "INFERENCE_DATA_PREPROCESS_FAILED"
    },
    {
      "asset_id": "71a0df4bd5966a33818af2b5094cf197",
      "contact": "1**********",
      "cover_download_url": "https://example.com/65e9fb9ac78546268e7d60d5003bfbdc_cover?param1=XXX\u0026param2=YYY",
      "create_time": "2023-11-29T11:19:22Z",
      "job_id": "65e9fb9ac78546268e7d60d5003bfbdc",
      "last_update_time": "2023-12-01T07:58:26Z",
      "matting_type": "AI",
      "model_version": "V3",
      "name": "名字10",
      "project_id": "***",
      "state": "INFERENCE_DATA_PREPROCESS_FAILED"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
