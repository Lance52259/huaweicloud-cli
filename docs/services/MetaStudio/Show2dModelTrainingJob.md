# Show2dModelTrainingJob

该接口用于查询分身数字人模型训练任务详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-training-manage/user/jobs/{{job_id}}`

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
  --job_id
    required    string    path    任务ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio Show2dModelTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio Show2dModelTrainingJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio Show2dModelTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  name
    string    分身数字人模型名称。该名称会作为资产库中分身数字人模型资产名称。
  state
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
  asset_id
    string    模型资产ID。
  project_id
    string    模型资产所属项目ID。
  cover_download_url
    string    分身数字人模型封面下载URL。URL有效期24小时。
  last_update_time
    string    用户最近一次更新任务的时间（包括租户创建或者重新提交），格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”
  create_time
    string    创建时间，格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”
  contact
    string    分身数字人训练任务创建者的手机号。
  batch_name
    string    分身数字人训练任务的批次名称。
  tags.[N]
    array<string>    分身数字人训练任务标签。
  model_version
    string    分身数字人模型版本。默认是V3.2版本模型。
    * V3.2：V3.2版本模型
    * V3.3: 极速版flexus用的训练模型
    > * V3和V2版本已废弃不用
  matting_type
    string    抠图类型。默认是AI。
    * AI：AI抠图
    * MANUAL：人工抠图
  model_resolution
    string    分身数字人模型分辨率。默认是1080P。
    * 1080P：1080P。支持1080P及720P的视频输出。
    * 4K：4K。支持4K、1080P及720P的视频输出。
  app_user_id
    string    自定义用户id（如创建任务时设置了X-App-UserId则会携带）。
  is_flexus
    boolean    是否是基础版的形象训练
  is_live_copy
    boolean    是否是直播间复刻任务
  is_fast_flexus
    boolean    是否极速版flexus
  is_only_human_model
    boolean    是否只训练形象模型，不训练声音模型。仅Flexus版本时有效，默认false。
  optional_training_location.[N]
    array<string>    可选训练region
  is_background_replacement
    boolean    分身数字人是否需要背景替换。需要背景替换的分身数字人训练视频需要绿幕拍摄。
  is_ondemand_resource
    boolean    是否按需任务
  training_video_download_url
    string    分身数字人训练视频下载URL。24小时内有效。
  id_card_image1_download_url
    string    身份证正面照片下载URL。24小时内有效。
  id_card_image2_download_url
    string    身份证反面照片下载URL。24小时内有效。
  grant_file_download_url
    string    授权书下载URL。24小时内有效。
  pre_beauty_image_download_url
    string    美白前图片下载url。
  external_action_json_data_download_url
    string    授权书下载URL。24小时内有效。
  action_video_download_url
    string    动作视频
  post_beauty_image_download_url
    string    美白后图片下载url。
  audio_file_download_url
    string    音频文件下载url。
  action_mark_file_download_url
    string    动作标定文件下载url。
  action_mark_file_upload_url
    string    动作标定文件上传url。
  operation_logs.[N].operate_time
    string    操作时间,格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”
  operation_logs.[N].log_type
    string    命令执行结果。
    * USER_CREATE_JOD：用户开始分身数字人定制
    * USER_VERIFYING_SUBMITTED：用户提交审核
    * SYSTEM_VERIFY_FAILED：自动审核失败
    * ADMIN_UPDATE_BEAUTY_LEVEL：管理员更新美白等级
    * ADMIN_UPDATE_JOB_PRIORITY：管理员更新任务等级
    * SYSTEM_VERIFY_SUCCESS：自动审核成功
    * ADMIN_VERIFY_SUCCESS：人工审核通过
    * ADMIN_VERIFY_FAILED：人工审核不通过
    * SYSTEM_TRAIN_DATA_PREPROCESSING：训练数据预处理中
    * SYSTEM_TRAIN_DATA_PREPROCESS_FAILED：训练数据预处理失败
    * SYSTEM_TRAIN_DATA_PREPROCESS_SUCCESS：训练数据预处理成功
    * SYSTEM_ACTION_GENERATE_DATA_PREPROCESSING：动作编排原子动作生成中
    * SYSTEM_ACTION_GENERATE_DATA_SUCCESS：动作编排原子动作生成成功
    * SYSTEM_ACTION_GENERATE_ORI_SUCCESS：动作编排资产数据生成成功
    * SYSTEM_ACTION_GENERATE_DATA_FAILED：动作编排原子动作生成失败
    * SYSTEM_ACTION_GENERATE_ORI_FAILED：动作编排资产数据生成失败
    * SYSTEM_ACTION_GENERATE_ORI_PREPROCESSING：动作编排资产数据生成中
    * SYSTEM_TRAINING：开始训练
    * ADMIN_STOP_TRAINING_DATA_PREPROCESS：人工中止训练
    * ADMIN_STOP_BEAUTY_PREPROCESS：人工中止美白
    * ADMIN_STOP_INFERENCE_DATA_PREPROCESS：人工中止推理预处理
    * ADMIN_STOP_TRAIN：人工终止训练
    * SYSTEM_TRAIN_FAILED：训练失败
    * SYSTEM_TRAIN_SUCCESS：训练成功
    * SYSTEM_INFERENCE_DATA_PREPROCESSING：推理数据预处理中
    * SYSTEM_INFERENCE_DATA_PREPROCESS_FAILED：推理数据预处理失败
    * SYSTEM_INFERENCE_DATA_PREPROCESS_SUCCESS：推理数据预处理成功
    * SYSTEM_JOB_SUCCESS：任务处理完成
    * ADMIN_MASK_UPLOADED：遮罩文件上传完成（已废弃）
    * ADMIN_UPDATE_VIDEO：管理员更换视频
    * ADMIN_UPDATE_ACTION_VIDEO：管理员更换动作编排视频
    * ADMIN_RESET：管理员一键重置
    * ADMIN_ACCEPT：管理员通过
    * USER_REPAIR：用户修复
    * SYSTEM_UPDATE_COVER：更换封面
    * SYSTEM_ANALYSE_FILE_INFO：系统解析文件信息
    * ADMIN_SET_SILENCE_REPEAT_NUM：管理员设置静默轮数
    * SYSTEM_MARKABLE_VIDEO：标记视频生成任务
    * SYSTEM_MASK_VERIFY_VIDEO：校验视频生成任务
    * SYSTEM_MASK_VERIFY_VIDEO_SUCCESS：校验视频生成成功
    * SYSTEM_MASK_VERIFY_VIDEO_FAILED：校验视频生成失败
    * SYSTEM_MARKABLE_VIDEO_SUCCESS：标记视频生成成功
    * SYSTEM_BEAUTY_PREPROCESSING：美白处理中
    * SYSTEM_BEAUTY_PREPROCESS_FAILED：美白处理失败
    * ADMIN_CONFIRM_ACTION：管理员确认动作
    * ADMIN_STOP_ACTION_GENERATE_DATA_PREPROCESS：人工中止原子动作生成
    * ADMIN_STOP_ACTION_GENERATE_ORI_PREPROCESS：人工中止动作编排
    * SYSTEM_BEAUTY_PREPROCESS_SUCCESS：美白视频训练预处理成功
    * SYSTEM_COMPILE_FAILED：转编译失败
    * SYSTEM_COMPILE_SUCCESS：转编译成功
    * SYSTEM_MARKABLE_VIDEO_FAILED：标记视频生成失败
    * ADMIN_UPDATE_COMPILE：管理员更新转编译配置
    * ADMIN_UPDATE_INFERENCE_DATA_PROCESS_VIDEO：管理员更新推理预处理时间段信息
    * SYSTEM_EXECUTE_COMPILE：执行转编译
    * SYSTEM_EXECUTE_BEAUTY：执行美白处理
    * SYSTEM_MASK_VIDEO_AND_ACTION_TIME_SUCCESS：自动标记成功
    * SYSTEM_MASK_VIDEO_AND_ACTION_TIME_FAILED：自动标记失败
    * USER_UPDATE_VIDEO：用户更换视频
    * ADMIN_UPLOAD_JSON_DATA：管理员上传动作数据
    * ADMIN_DELETE_JSON_DATA：管理员删除动作数据
    * ADMIN_UPDATE_GENERAL_CONFIG：管理员更新通用配置
    * ADMIN_MASK_ACTION_TIME：管理员标记
    * STOP_COMPILE：人工中止转编译
    * MAKE_TEST_VIDEO：测试视频
    * ADMIN_SET_FLEXUS_RETRY_COUNT：管理员设置flexus任务重试次数
    * USER_DELETE_JOB_VIDEO：用户删除任务相关视频
    * ADMIN_SET_VIDEO_ROTATION_ANGLE：管理员设置视频旋转角度
    * ADMIN_RE_SET_VIDEO_ROTATION_ANGLE：管理员恢复视频旋转角度
    * SYSTEM_SET_VIDEO_ROTATION_ANGLE_SUCCESS：视频旋转成功
    * SYSTEM_SET_VIDEO_ROTATION_ANGLE_FAILED：视频旋转失败
    * COMPILE_JOB_IS_CONSUME：转编译任务被消费
    * RESTART_TEST_VIDEO_CHECK: 重新执行测试视频检测
    * SKIP_TEST_VIDEO_CHECK:跳过测试视频检测
    * WAIT_TEST_VIDEO_CHECK:等待测试视频检测
    * TEST_VIDEO_CHECK_PROCESSING:测试视频检测中
    * TEST_VIDEO_CHECK_SUCCESS:测试视频检测成功
    * TEST_VIDEO_CHECK_FAILED:测试视频检测失败
    * REDO_INFERENCE_PREPROCESSING：重新预处理推理数据
    * REDO_TRAINING_PREPROCESSING：重新预处理训练数据
    * REDO_TRAINING：重新训练
    * REDO_ACTION_DATA_GENERATE：重新生成原子动作
    * REDO_ACTION_ORI_GENERATE：重新动作编排
    * VIDEO_ANALYZE_PROCESSING：视频检测中
    * VIDEO_ANALYZE_SUCCESS：视频检测通过
    * VIDEO_ANALYZE_FAILED：视频检测未通过
    * ADMIN_RESOLUTION_NORMALIZE：管理员分辨率归一化
    * SYSTEM_SET_RESOLUTION_NORMALIZE_SUCCESS：管理员分辨率归一化成功
    * SYSTEM_SET_RESOLUTION_NORMALIZE_FAILED：管理员分辨率归一化失败
    * SYSTEM_ACTION_MARK_PREPROCESS_FAILED 动作标定任务失败
    * SYSTEM_ACTION_MARK_PREPROCESSING：动作标定任务生成中
    * SYSTEM_ACTION_MARK_PREPROCESS_SUCCESS：动作标定任务成功
    * REDO_ACTION_MARK：重新生成原子动作标记
    * CONFIRM_ACTION_MARK：确定预标记原子动作
    * MANUL_STOP_ACTION_MARK：中止动作标定
    * TIME_OUT_RETRY：超时重试
  operation_logs.[N].log_description
    string    日志描述。用于记录人工或自动审核不通过时的审核意见。
  operation_logs.[N].operate_user
    string    操作人员。
    * USER：用户
    * ADMIN：管理员
    * SYSTEM：系统
  operation_logs.[N].error_code
    string    系统自动驳回时的错误码：
    * 44005901：视频分辨率不符合要求，目前只接受 1080p(1920x1080, 1080x1920) 或 4K(3840x2160, 2160x3840) 这四种分辨率
  operation_logs.[N].redo_reasons.[N]
    array<string>    任务被管理员重新执行的问题原因列表。
  verify_video_matting_info.[N].dx
    integer    区域左上角像素点的X轴位置值。
  verify_video_matting_info.[N].dy
    integer    区域左上角像素点的Y轴位置值。
  verify_video_matting_info.[N].width
    integer    区域宽度像素值。
  verify_video_matting_info.[N].height
    integer    区域高度像素值。
  verify_video_matting_info.[N].method
    string    资源操作类型。
    * RESERVED: 视频不需要抠绿的区域。
    * DELETE：视频需要抠绿的区域。
    * NO_DEGREEN：视频不需要去绿的区域。
  comment_logs.[N].operate_time
    string    操作时间,格式遵循：RFC 3339。 例 “2020-07-30T10:43:17Z”
  comment_logs.[N].comment_type
    string    * USER_REJECT：用户驳回
    * USER_COMMENT：用户评论
    * ADMIN_COMMENT：管理员评论
  comment_logs.[N].comment_title
    string    标题。
  comment_logs.[N].comment_message
    string    消息。
  comment_logs.[N].attachment_download_url.[N]
    array<string>    附件下载地址
  samples.[N]
    array<string>    原子动作样例详情。
  is_mask_file_uploaded
    boolean    遮罩文件是否已上传。
  mask_file_download_url
    string    遮罩下载URL。24小时内有效。
  verify_video_download_url
    string    制作审核视频
  markable_video_download_url
    string    标注视频url下载链接。24小时内有效。
  markable_action_video_download_url
    string    动作标注视频url下载链接。24小时内有效。
  traning_video_mark_info.video_start_time
    string    训练视频起始时间。格式：“HH:MM:SS.mmm”。
  traning_video_mark_info.video_end_time
    string    训练视频结束时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_video_mark_info.video_start_time
    string    选取推理数据预处理视频起始时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_video_mark_info.video_end_time
    string    选取推理数据预处理视频结束时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_video_mark_info.chat_video_start_time
    string    选取推理数据预处理智能交互视频起始时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_video_mark_info.chat_video_end_time
    string    选取推理数据预处理智能交互视频结束时间。格式：“HH:MM:SS.mmm”。
  voice_properties.job_tag
    string    任务标签，为Flexus版声音的配置。
      * ECOMMERCE: 电商
      * NEWS: 新闻
      * MARKETING: 营销
  voice_properties.sex
    string    语音性别，是男性声音还是女性声音，为Flexus版声音的配置。
    * FEMALE: 女性
    * MALE: 男性
  voice_properties.language
    string    训练语言，当前仅支持中文，为Flexus版声音的配置。
    * CN: 中文
    * EN: 英文
  inference_data_process_action_mark_info.action_info.[N].action_start_time
    string    选取推理数据预处理视频起始时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_action_mark_info.action_info.[N].action_end_time
    string    选取推理数据预处理视频结束时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_action_mark_info.action_info.[N].action_type
    string    动作类型。
    * SILENCE: 静默
    * ACTION：动作
  inference_data_process_chat_action_mark_info.action_info.[N].action_start_time
    string    选取推理数据预处理视频起始时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_chat_action_mark_info.action_info.[N].action_end_time
    string    选取推理数据预处理视频结束时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_chat_action_mark_info.action_info.[N].action_type
    string    动作类型。
    * SILENCE: 静默
    * ACTION：动作
  inference_data_process_eye_correction_mark_info.eye_correction_start_time
    string    选取推理数据预处理眼神矫正起始时间。格式：“HH:MM:SS.mmm”。
  inference_data_process_eye_correction_mark_info.eye_correction_end_time
    string    选取推理数据预处理眼神矫正结束时间。格式：“HH:MM:SS.mmm”。
  is_background_replacement
    boolean    分身数字人是否需要背景替换。需要背景替换的分身数字人训练视频需要绿幕拍摄。
  model_resolution
    string    分身数字人模型分辨率。默认是1080P。
    * 1080P：1080P。支持1080P及720P的视频输出。
    * 4K：4K。支持4K、1080P及720P的视频输出。
  worker_type.[N]
    array<string>    转编译任务机型
  app_user_id
    string    自定义用户id（如创建任务时设置了X-App-UserId则会携带）。
  voice_train_job_id
    string    声音训练任务id。
  flexus_retry_count
    integer    flexus版本任务剩余可以重训的次数，每重训一次减1，减到0时不可再重训。
  audio_source_type
    string    声音来源类型
    * VIDEO：视频中抽取音频
    * AUDIO：单独上传的音频
  supported_service.[N]
    array<string>    该任务所生成的模型支持的业务类型，可多选。
    
    Flexus版数字人仅支持选择“VIDEO_2D”。
  allocated_resource.resource_id
    string    资源ID。
  allocated_resource.charge_mode
    string    资源计费类型。
    * PERIODIC: 包周期
    * ONE_TIME：一次性计费
    > * 一次性计费包括：租户订购的一次性资源，SP管理员分配给租户的一次性资源。
    * ON_DEMAND: 按需
  allocated_resource.expire_time
    string    资源过期时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  train_video_rotation_state
    string    训练视频旋转任务状态。
    * WAITING：等待中
    * PROCESSING：转编译中
    * SUCCESS：转编译成功
    * FAILED：转编译失败
  action_video_rotation_state
    string    训练视频旋转任务状态。
    * WAITING：等待中
    * PROCESSING：转编译中
    * SUCCESS：转编译成功
    * FAILED：转编译失败
  sub_training_job_info.[N].job_id
    string    任务id
  sub_training_job_info.[N].sub_job_type
    string    子任务类型
  sub_training_job_info.[N].heart_beat_id
    string    子任务心跳id
  sub_training_job_info.[N].state
    string    任务状态
  sub_training_job_info.[N].create_time
    integer    创建时间
  sub_training_job_info.[N].last_update_time
    integer    最后更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "comment_logs": [],
  "contact": "1**********",
  "cover_download_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_cover?param1=XXX\u0026param2=YYY",
  "create_time": "2023-12-09T07:31:37Z",
  "grant_file_download_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_grantFile?param1=XXX\u0026param2=YYY",
  "id_card_image1_download_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_idCardImage1?param1=XXX\u0026param2=YYY",
  "id_card_image2_download_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_idCardImage2?param1=XXX\u0026param2=YYY",
  "is_background_replacement": true,
  "is_mask_file_uploaded": false,
  "job_id": "efc5300ecdba4ea48d1ff13a9d907bc0",
  "markable_video_download_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_markableData?param1=XXX\u0026param2=YYY",
  "matting_type": "AI",
  "model_resolution": "1080P",
  "model_version": "V3",
  "name": "测试名字",
  "operation_logs": [
    {
      "log_type": "USER_CREATE_JOD",
      "operate_time": "2023-12-09T07:31:37Z",
      "operate_user": "USER"
    },
    {
      "log_type": "SYSTEM_MARKABLE_VIDEO",
      "operate_time": "2023-12-09T07:31:43Z",
      "operate_user": "SYSTEM"
    },
    {
      "log_type": "USER_VERIFYING_SUBMITTED",
      "operate_time": "2023-12-09T07:31:43Z",
      "operate_user": "USER"
    },
    {
      "log_type": "SYSTEM_VERIFY_SUCCESS",
      "operate_time": "2023-12-09T07:31:43Z",
      "operate_user": "SYSTEM"
    },
    {
      "log_type": "SYSTEM_MARKABLE_VIDEO_SUCCESS",
      "operate_time": "2023-12-09T07:32:45Z",
      "operate_user": "SYSTEM"
    }
  ],
  "project_id": "***",
  "state": "MANUAL_VERIFYING",
  "training_video_download_url": "https://example.com/efc5300ecdba4ea48d1ff13a9d907bc0_trainingVideo?param1=XXX\u0026param2=YYY",
  "verify_video_download_url": "null"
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
