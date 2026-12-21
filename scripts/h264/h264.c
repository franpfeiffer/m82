#include <libavcodec/avcodec.h>
#include <libavutil/log.h>
#include <string.h>

static AVCodecContext *ctx;
static AVPacket *pkt;
static AVFrame *frame;
static uint8_t *out;
static int outSize, width, height, color;
static double pts;

int h264_open(const uint8_t *extra, int size) {
    av_log_set_level(AV_LOG_QUIET);
    const AVCodec *codec = avcodec_find_decoder(AV_CODEC_ID_H264);
    ctx = avcodec_alloc_context3(codec);
    ctx->extradata = av_mallocz(size + AV_INPUT_BUFFER_PADDING_SIZE);
    memcpy(ctx->extradata, extra, size);
    ctx->extradata_size = size;
    pkt = av_packet_alloc();
    frame = av_frame_alloc();
    return avcodec_open2(ctx, codec, NULL);
}

int h264_send(const uint8_t *data, int size, double time) {
    if (!data) {
        return avcodec_send_packet(ctx, NULL);
    }
    av_new_packet(pkt, size);
    memcpy(pkt->data, data, size);
    pkt->pts = (int64_t)time;
    int r = avcodec_send_packet(ctx, pkt);
    av_packet_unref(pkt);
    return r;
}

uint8_t *h264_receive(void) {
    if (avcodec_receive_frame(ctx, frame) < 0) {
        return NULL;
    }
    if (frame->format != AV_PIX_FMT_YUV420P && frame->format != AV_PIX_FMT_YUVJ420P) {
        av_frame_unref(frame);
        return NULL;
    }
    width = frame->width & ~1;
    height = frame->height & ~1;
    int need = width * height * 3 / 2;
    if (need > outSize) {
        av_free(out);
        out = av_malloc(need);
        outSize = need;
    }
    uint8_t *d = out;
    for (int p = 0; p < 3; p++) {
        int w = p ? width / 2 : width, h = p ? height / 2 : height;
        for (int y = 0; y < h; y++) {
            memcpy(d, frame->data[p] + y * frame->linesize[p], w);
            d += w;
        }
    }
    pts = (double)frame->best_effort_timestamp;
    color = frame->color_primaries | frame->color_trc << 8 | frame->colorspace << 16 | (frame->color_range == AVCOL_RANGE_JPEG || frame->format == AV_PIX_FMT_YUVJ420P) << 24;
    av_frame_unref(frame);
    return out;
}

int h264_width(void) { return width; }
int h264_height(void) { return height; }
double h264_pts(void) { return pts; }
int h264_color(void) { return color; }

void h264_close(void) {
    avcodec_free_context(&ctx);
    av_packet_free(&pkt);
    av_frame_free(&frame);
}
