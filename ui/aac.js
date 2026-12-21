const SF_HUFF = [[262120,262118,262119,262117,524277,524273,524269,524278,524270,524271,524272,524284,524285,524287,524286,524279,524280,524283,524281,262116,524282,262115,131055,131056,65525,131054,65522,65523,65524,65521,32758,32759,16377,16373,16375,16371,16374,16370,8183,8181,4089,4087,4086,2041,4084,2040,1017,1015,1013,504,503,250,248,246,121,58,56,26,11,4,0,10,12,27,57,59,120,122,247,249,502,505,1012,1014,1016,2037,2036,2038,2039,4085,4088,8180,8182,8184,16376,16372,65520,32756,65526,32757,262114,524249,524250,524251,524252,524253,524254,524248,524242,524243,524244,524245,524246,524274,524255,524263,524264,524265,524266,524267,524262,524256,524257,524258,524259,524260,524261,524247,524268,524276,524275],[18,18,18,18,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,18,19,18,17,17,16,17,16,16,16,16,15,15,14,14,14,14,14,14,13,13,12,12,12,11,12,11,10,10,10,9,9,8,8,8,7,6,6,5,4,3,1,4,4,5,6,6,7,7,8,8,9,9,10,10,10,11,11,11,11,12,12,13,13,13,14,14,16,15,16,15,18,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19,19]];
const SPEC_HUFF = [[[2040,497,2045,1013,104,1008,2039,492,2037,1009,114,1012,116,17,118,491,108,1014,2044,481,2033,496,97,502,2034,490,2043,498,105,493,119,23,111,486,100,485,103,21,98,18,0,20,101,22,109,489,99,484,107,19,113,483,112,499,2046,487,2035,495,96,494,2032,482,2042,1011,106,488,117,16,115,500,110,1015,2038,480,2041,1010,102,501,2047,503,2036],[11,9,11,10,7,10,11,9,11,10,7,10,7,5,7,9,7,10,11,9,11,9,7,9,11,9,11,9,7,9,7,5,7,9,7,9,7,5,7,5,1,5,7,5,7,9,7,9,7,5,7,9,7,9,11,9,11,9,7,9,11,9,11,10,7,9,7,5,7,9,7,10,11,9,11,10,7,9,11,9,11]],[[499,111,509,235,35,234,503,232,506,242,45,112,32,6,43,110,40,233,505,102,248,231,27,241,500,107,501,236,42,108,44,10,39,103,26,245,36,8,31,9,0,7,29,11,48,239,28,100,30,12,41,243,47,240,508,113,498,244,33,230,247,104,504,238,34,101,49,2,38,237,37,106,507,114,510,105,46,246,511,109,502],[9,7,9,8,6,8,9,8,9,8,6,7,6,5,6,7,6,8,9,7,8,8,6,8,9,7,9,8,6,7,6,5,6,7,6,8,6,5,6,5,3,5,6,5,6,8,6,7,6,5,6,8,6,8,9,7,9,8,6,8,8,7,9,8,6,7,6,4,6,8,6,7,9,7,9,7,6,8,9,7,9]],[[0,9,239,11,25,240,491,486,1010,10,53,495,52,55,489,493,487,1011,494,1005,8186,492,498,2041,2040,1016,4088,8,56,1014,54,117,1009,1003,1004,4084,24,118,2036,57,116,1007,499,500,2038,488,1002,8188,242,497,4091,1013,2035,4092,238,1015,32766,496,2037,32765,8187,16378,65535,241,1008,16380,490,1006,16379,4086,4090,32764,2034,4085,65534,1012,2039,32763,4087,4089,32762],[1,4,8,4,5,8,9,9,10,4,6,9,6,6,9,9,9,10,9,10,13,9,9,11,11,10,12,4,6,10,6,7,10,10,10,12,5,7,11,6,7,10,9,9,11,9,10,13,8,9,12,10,11,12,8,10,15,9,11,15,13,14,16,8,10,14,9,10,14,12,12,15,11,12,16,10,11,15,12,12,15]],[[7,22,246,24,8,239,495,243,2040,25,23,237,21,1,226,240,112,1008,494,241,2042,238,228,1010,2038,1007,2045,5,20,242,9,4,229,244,232,1012,6,2,231,3,0,107,227,105,499,235,230,1014,110,106,500,1004,496,1017,245,236,2043,234,111,1015,2041,1011,4095,233,109,1016,108,104,501,1006,498,2036,2039,1009,4094,1005,497,2037,2046,1013,2044],[4,5,8,5,4,8,9,8,11,5,5,8,5,4,8,8,7,10,9,8,11,8,8,10,11,10,11,4,5,8,4,4,8,8,8,10,4,4,8,4,4,7,8,7,9,8,8,10,7,7,9,10,9,10,8,8,11,8,7,10,11,10,12,8,7,10,7,7,9,10,9,11,11,10,12,10,9,11,11,10,11]],[[8191,4087,2036,2024,1009,2030,2041,4088,8189,4093,2033,1000,488,240,492,1006,2034,4090,4084,1007,498,232,112,236,496,1002,2035,2027,491,234,26,8,25,238,495,2029,1008,242,115,11,0,10,113,243,2025,2031,494,239,24,9,27,235,489,2028,2038,1003,499,237,114,233,497,1005,2039,4086,2032,1001,493,241,490,1004,2040,4089,8188,4092,4085,2026,1011,1010,2037,4091,8190],[13,12,11,11,10,11,11,12,13,12,11,10,9,8,9,10,11,12,12,10,9,8,7,8,9,10,11,11,9,8,5,4,5,8,9,11,10,8,7,4,1,4,7,8,11,11,9,8,5,4,5,8,9,11,11,10,9,8,7,8,9,10,11,12,11,10,9,8,9,10,11,12,13,12,12,11,10,10,11,12,13]],[[2046,1021,497,491,500,490,496,1020,2045,1014,485,234,108,113,104,240,486,1015,499,239,50,39,40,38,49,235,503,488,111,46,8,4,6,41,107,494,495,114,45,2,0,3,47,115,506,487,110,43,7,1,5,44,109,492,505,238,48,36,42,37,51,236,498,1016,484,237,106,112,105,116,241,1018,2047,1017,502,493,504,489,501,1019,2044],[11,10,9,9,9,9,9,10,11,10,9,8,7,7,7,8,9,10,9,8,6,6,6,6,6,8,9,9,7,6,4,4,4,6,7,9,9,7,6,4,4,4,6,7,9,9,7,6,4,4,4,6,7,9,9,8,6,6,6,6,6,8,9,10,9,8,7,7,7,7,8,10,11,10,9,9,9,9,9,10,11]],[[0,5,55,116,242,491,1005,2039,4,12,53,113,236,238,494,501,54,52,114,234,241,489,499,1013,115,112,235,240,497,496,1004,1018,243,237,488,495,1007,1009,1017,2043,493,239,490,498,1011,1016,2041,2044,1006,492,500,1012,1015,2040,4093,4094,2038,1008,1010,1014,2042,2045,4092,4095],[1,3,6,7,8,9,10,11,3,4,6,7,8,8,9,9,6,6,7,8,8,9,9,10,7,7,8,8,9,9,10,10,8,8,9,9,10,10,10,11,9,8,9,9,10,10,11,11,10,9,9,10,10,11,12,12,11,10,10,10,11,11,12,12]],[[14,5,16,48,111,241,506,1022,3,0,4,18,44,106,117,248,15,2,6,20,46,105,114,245,47,17,19,42,50,108,236,250,113,43,45,49,109,112,242,505,239,104,51,107,110,238,249,1020,504,116,115,237,240,246,502,509,1021,243,244,247,503,507,508,1023],[5,4,5,6,7,8,9,10,4,3,4,5,6,7,7,8,5,4,4,5,6,7,7,8,6,5,5,6,6,7,8,8,7,6,6,6,7,7,8,9,8,7,6,7,7,8,8,10,9,7,7,8,8,8,9,9,10,8,8,8,9,9,9,10]],[[0,5,55,231,478,974,985,1992,1997,4040,4061,8164,8172,4,12,53,114,234,237,482,977,979,992,2008,4047,4053,54,52,113,232,236,481,975,989,987,2000,4039,4052,4068,230,112,233,477,483,978,988,1996,1994,2014,4056,4074,8155,479,235,476,486,981,990,1995,2013,2012,4045,4066,4071,8161,976,480,484,982,1989,2001,2011,4050,2016,4057,4075,8163,8169,1988,485,983,1990,1999,2010,4043,4058,4067,4073,8166,8179,8183,2003,984,993,2004,2009,4051,4062,8157,8153,8162,8170,8177,8182,2002,980,986,1991,2007,2018,4046,4059,8152,8174,16368,8180,16370,2017,991,1993,2006,4042,4048,4069,4070,8171,8175,16371,16372,16373,4064,1998,2005,4038,4049,4065,8160,8168,8176,16369,16376,16374,32764,4072,2015,4041,4055,4060,8156,8159,8173,8181,16377,16379,32765,32766,8167,4044,4054,4063,8158,8154,8165,8178,16378,16375,16380,16381,32767],[1,3,6,8,9,10,10,11,11,12,12,13,13,3,4,6,7,8,8,9,10,10,10,11,12,12,6,6,7,8,8,9,10,10,10,11,12,12,12,8,7,8,9,9,10,10,11,11,11,12,12,13,9,8,9,9,10,10,11,11,11,12,12,12,13,10,9,9,10,11,11,11,12,11,12,12,13,13,11,9,10,11,11,11,12,12,12,12,13,13,13,11,10,10,11,11,12,12,13,13,13,13,13,13,11,10,10,11,11,11,12,12,13,13,14,13,14,11,10,11,11,12,12,12,12,13,13,14,14,14,12,11,11,12,12,12,13,13,13,14,14,14,15,12,11,12,12,12,13,13,13,13,14,14,15,15,13,12,12,12,13,13,13,13,14,14,14,14,15]],[[34,8,29,38,95,211,463,976,983,1005,2032,2038,4093,7,0,1,9,32,84,96,213,220,468,973,990,2023,28,2,6,12,30,40,91,205,217,462,476,985,1009,37,11,10,13,36,87,97,204,221,460,478,979,999,93,33,31,35,39,89,100,216,223,466,482,989,1006,209,85,41,86,88,98,206,224,226,474,980,995,2027,457,94,90,92,99,202,218,455,458,480,987,1000,2028,483,210,203,208,215,219,454,469,472,970,986,2026,2033,481,212,207,214,222,225,464,470,977,981,1010,2030,2043,1001,461,456,459,465,471,479,975,992,1007,2022,2040,4090,1003,477,467,473,475,978,972,988,1002,2029,2035,2041,4089,2034,974,484,971,984,982,994,997,2024,2036,2037,2039,4091,2042,1004,991,993,996,998,1008,2025,2031,4088,4094,4092,4095],[6,5,6,6,7,8,9,10,10,10,11,11,12,5,4,4,5,6,7,7,8,8,9,10,10,11,6,4,5,5,6,6,7,8,8,9,9,10,10,6,5,5,5,6,7,7,8,8,9,9,10,10,7,6,6,6,6,7,7,8,8,9,9,10,10,8,7,6,7,7,7,8,8,8,9,10,10,11,9,7,7,7,7,8,8,9,9,9,10,10,11,9,8,8,8,8,8,9,9,9,10,10,11,11,9,8,8,8,8,8,9,9,10,10,10,11,11,10,9,9,9,9,9,9,10,10,10,11,11,12,10,9,9,9,9,10,10,10,10,11,11,11,12,11,10,9,10,10,10,10,10,11,11,11,11,12,11,10,10,10,10,10,10,11,11,12,12,12,12]],[[0,6,25,61,156,198,423,912,962,991,2022,2035,4091,2028,4090,4094,910,5,1,8,20,55,66,146,175,401,421,437,926,960,930,973,2006,174,23,7,9,24,57,64,142,163,184,409,428,449,945,918,958,970,157,60,21,22,26,59,68,145,165,190,406,430,441,929,913,933,981,148,154,54,56,58,65,140,155,176,195,414,427,444,927,911,937,975,147,191,62,63,67,69,158,167,185,404,418,442,451,934,935,955,980,159,416,143,141,144,152,166,182,196,415,431,447,921,959,948,969,999,168,438,171,164,170,178,194,197,408,420,440,908,932,964,966,989,1000,173,943,402,189,188,398,407,410,419,433,909,920,951,979,977,987,2013,180,990,425,411,412,417,426,429,435,907,946,952,974,993,992,2002,2021,183,2019,443,424,422,432,434,439,923,922,954,949,982,2007,996,2008,2026,186,2024,928,445,436,906,452,914,938,944,956,983,2004,2012,2011,2005,2032,193,2043,968,931,917,925,940,942,965,984,994,998,2020,2023,2016,2025,2039,400,2034,915,446,448,916,919,941,963,961,978,2010,2009,2015,2027,2036,2042,405,2040,957,924,939,936,947,953,976,995,997,2018,2014,2029,2033,2041,2044,403,4093,988,950,967,972,971,985,986,2003,2017,2030,2031,2037,2038,4092,4095,413,450,181,161,150,151,149,153,160,162,172,169,177,179,187,192,399,4],[4,5,6,7,8,8,9,10,10,10,11,11,12,11,12,12,10,5,4,5,6,7,7,8,8,9,9,9,10,10,10,10,11,8,6,5,5,6,7,7,8,8,8,9,9,9,10,10,10,10,8,7,6,6,6,7,7,8,8,8,9,9,9,10,10,10,10,8,8,7,7,7,7,8,8,8,8,9,9,9,10,10,10,10,8,8,7,7,7,7,8,8,8,9,9,9,9,10,10,10,10,8,9,8,8,8,8,8,8,8,9,9,9,10,10,10,10,10,8,9,8,8,8,8,8,8,9,9,9,10,10,10,10,10,10,8,10,9,8,8,9,9,9,9,9,10,10,10,10,10,10,11,8,10,9,9,9,9,9,9,9,10,10,10,10,10,10,11,11,8,11,9,9,9,9,9,9,10,10,10,10,10,11,10,11,11,8,11,10,9,9,10,9,10,10,10,10,10,11,11,11,11,11,8,11,10,10,10,10,10,10,10,10,10,10,11,11,11,11,11,9,11,10,9,9,10,10,10,10,10,10,11,11,11,11,11,11,9,11,10,10,10,10,10,10,10,10,10,11,11,11,11,11,11,9,12,10,10,10,10,10,10,10,11,11,11,11,11,11,12,12,9,9,8,8,8,8,8,8,8,8,8,8,8,8,8,8,9,5]]];
const SWB_LONG = [[0,4,8,12,16,20,24,28,32,36,40,44,48,52,56,64,72,80,88,96,108,120,132,144,156,172,188,212,240,276,320,384,448,512,576,640,704,768,832,896,960,1024],[0,4,8,12,16,20,24,28,32,36,40,44,48,52,56,64,72,80,88,96,108,120,132,144,156,172,188,212,240,276,320,384,448,512,576,640,704,768,832,896,960,1024],[0,4,8,12,16,20,24,28,32,36,40,44,48,52,56,64,72,80,88,100,112,124,140,156,172,192,216,240,268,304,344,384,424,464,504,544,584,624,664,704,744,784,824,864,904,944,984,1024],[0,4,8,12,16,20,24,28,32,36,40,48,56,64,72,80,88,96,108,120,132,144,160,176,196,216,240,264,292,320,352,384,416,448,480,512,544,576,608,640,672,704,736,768,800,832,864,896,928,1024],[0,4,8,12,16,20,24,28,32,36,40,48,56,64,72,80,88,96,108,120,132,144,160,176,196,216,240,264,292,320,352,384,416,448,480,512,544,576,608,640,672,704,736,768,800,832,864,896,928,1024],[0,4,8,12,16,20,24,28,32,36,40,48,56,64,72,80,88,96,108,120,132,144,160,176,196,216,240,264,292,320,352,384,416,448,480,512,544,576,608,640,672,704,736,768,800,832,864,896,928,960,992,1024],[0,4,8,12,16,20,24,28,32,36,40,44,52,60,68,76,84,92,100,108,116,124,136,148,160,172,188,204,220,240,260,284,308,336,364,396,432,468,508,552,600,652,704,768,832,896,960,1024],[0,4,8,12,16,20,24,28,32,36,40,44,52,60,68,76,84,92,100,108,116,124,136,148,160,172,188,204,220,240,260,284,308,336,364,396,432,468,508,552,600,652,704,768,832,896,960,1024],[0,8,16,24,32,40,48,56,64,72,80,88,100,112,124,136,148,160,172,184,196,212,228,244,260,280,300,320,344,368,396,424,456,492,532,572,616,664,716,772,832,896,960,1024],[0,8,16,24,32,40,48,56,64,72,80,88,100,112,124,136,148,160,172,184,196,212,228,244,260,280,300,320,344,368,396,424,456,492,532,572,616,664,716,772,832,896,960,1024],[0,8,16,24,32,40,48,56,64,72,80,88,100,112,124,136,148,160,172,184,196,212,228,244,260,280,300,320,344,368,396,424,456,492,532,572,616,664,716,772,832,896,960,1024],[0,12,24,36,48,60,72,84,96,108,120,132,144,156,172,188,204,220,236,252,268,288,308,328,348,372,396,420,448,476,508,544,580,620,664,712,764,820,880,944,1024],[0,12,24,36,48,60,72,84,96,108,120,132,144,156,172,188,204,220,236,252,268,288,308,328,348,372,396,420,448,476,508,544,580,620,664,712,764,820,880,944,1024]];
const SWB_SHORT = [[0,4,8,12,16,20,24,32,40,48,64,92,128],[0,4,8,12,16,20,24,32,40,48,64,92,128],[0,4,8,12,16,20,24,32,40,48,64,92,128],[0,4,8,12,16,20,28,36,44,56,68,80,96,112,128],[0,4,8,12,16,20,28,36,44,56,68,80,96,112,128],[0,4,8,12,16,20,28,36,44,56,68,80,96,112,128],[0,4,8,12,16,20,24,28,36,44,52,64,76,92,108,128],[0,4,8,12,16,20,24,28,36,44,52,64,76,92,108,128],[0,4,8,12,16,20,24,28,32,40,48,60,72,88,108,128],[0,4,8,12,16,20,24,28,32,40,48,60,72,88,108,128],[0,4,8,12,16,20,24,28,32,40,48,60,72,88,108,128],[0,4,8,12,16,20,24,28,36,44,52,60,72,88,108,128],[0,4,8,12,16,20,24,28,36,44,52,60,72,88,108,128]];
const NUM_SWB_LONG = [41,41,47,49,49,51,47,47,43,43,43,40,40];
const NUM_SWB_SHORT = [12,12,12,14,14,14,15,15,15,15,15,15,15];
const TNS_MAX_LONG = [31,31,34,40,42,51,46,46,42,42,42,39,39];
const TNS_MAX_SHORT = [9,9,10,14,14,14,14,14,14,14,14,14,14];
const TNS_COEF = [[0.0,-0.43388373,-0.7818315,-0.9749279,0.98480773,0.86602539,0.64278758,0.34202015],[0.0,-0.2079117,-0.40673664,-0.58778524,-0.74314481,-0.86602539,-0.95105654,-0.99452192,0.99573416,0.96182561,0.8951633,0.7980172,0.67369562,0.52643216,0.36124167,0.18374951],[0.0,-0.43388373,0.64278758,0.34202015],[0.0,-0.2079117,-0.40673664,-0.58778524,0.67369562,0.52643216,0.36124167,0.18374951]];
const RATES = [96000, 88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350];

const tree = ([codes, bits]) => {
    const t = [0, 0];
    for (let s = 0; s < codes.length; s++) {
        let node = 0;
        for (let i = bits[s] - 1; i >= 0; i--) {
            const b = 2 * node + ((codes[s] >>> i) & 1);
            if (i === 0) {
                t[b] = -(s + 1);
            } else {
                if (!t[b]) {
                    t[b] = t.length / 2;
                    t.push(0, 0);
                }
                node = t[b];
            }
        }
    }
    return Int32Array.from(t);
};

const SF_TREE = tree(SF_HUFF);
const SPEC_TREES = SPEC_HUFF.map(tree);
const MOD = [3, 3, 3, 3, 9, 9, 8, 8, 13, 13, 17];
const OFF = [1, 1, 0, 0, 4, 4, 0, 0, 0, 0, 0];
const POW43 = Float64Array.from({ length: 8192 }, (_, i) => Math.pow(i, 4 / 3));

class Bits {
    constructor(b) {
        this.b = b;
        this.p = 0;
    }
    bit() {
        const v = (this.b[this.p >> 3] >> (7 - (this.p & 7))) & 1;
        this.p++;
        return v;
    }
    read(n) {
        let v = 0;
        for (let i = 0; i < n; i++) {
            v = v * 2 + this.bit();
        }
        return v;
    }
    huff(t) {
        let n = 0;
        do {
            n = t[2 * n + this.bit()];
        } while (n > 0);
        if (n === 0) {
            throw new Error("aac: bad huffman code");
        }
        return -n - 1;
    }
}

const bessel = (x) => {
    let sum = 1, term = 1;
    for (let k = 1; k < 50; k++) {
        term *= (x / 2 / k) * (x / 2 / k);
        sum += term;
    }
    return sum;
};

const kbd = (n, alpha) => {
    const half = n / 2, w = new Float64Array(half + 1), out = new Float32Array(half);
    let total = 0;
    for (let j = 0; j <= half; j++) {
        const r = 2 * j / half - 1;
        w[j] = bessel(Math.PI * alpha * Math.sqrt(1 - r * r));
        total += w[j];
    }
    let acc = 0;
    for (let j = 0; j < half; j++) {
        acc += w[j];
        out[j] = Math.sqrt(acc / total);
    }
    return out;
};

const sine = (n) => Float32Array.from({ length: n / 2 }, (_, i) => Math.sin(Math.PI / n * (i + 0.5)));
const WINDOWS = [[sine(2048), sine(256)], [kbd(2048, 4), kbd(256, 6)]];

const plan = (m) => {
    const n = m / 2, bits = Math.log2(n), rev = new Uint32Array(n);
    for (let i = 0; i < n; i++) {
        let r = 0;
        for (let b = 0; b < bits; b++) {
            r |= ((i >> b) & 1) << (bits - 1 - b);
        }
        rev[i] = r;
    }
    const tw = (f) => Float64Array.from({ length: n }, (_, i) => f(i));
    return {
        m, n, rev,
        fc: tw((i) => Math.cos(2 * Math.PI * i / n)), fs: tw((i) => -Math.sin(2 * Math.PI * i / n)),
        pc: tw((k) => Math.cos(-Math.PI * (4 * k + 1) / (4 * m))), ps: tw((k) => Math.sin(-Math.PI * (4 * k + 1) / (4 * m))),
        qc: tw((k) => Math.cos(-Math.PI * k / m)), qs: tw((k) => Math.sin(-Math.PI * k / m)),
        re: new Float64Array(n), im: new Float64Array(n), y: new Float64Array(m),
    };
};
const PLANS = { 1024: plan(1024), 128: plan(128) };

const imdct = (x, off, m, out) => {
    const p = PLANS[m], { n, re, im, y } = p;
    for (let k = 0; k < n; k++) {
        const a = x[off + 2 * k], b = x[off + m - 1 - 2 * k], j = p.rev[k];
        re[j] = a * p.pc[k] - b * p.ps[k];
        im[j] = a * p.ps[k] + b * p.pc[k];
    }
    for (let size = 2; size <= n; size <<= 1) {
        const half = size >> 1, step = n / size;
        for (let i = 0; i < n; i += size) {
            for (let j = 0; j < half; j++) {
                const c = p.fc[j * step], s = p.fs[j * step], a = i + j, b = a + half;
                const tr = re[b] * c - im[b] * s, ti = re[b] * s + im[b] * c;
                re[b] = re[a] - tr;
                im[b] = im[a] - ti;
                re[a] += tr;
                im[a] += ti;
            }
        }
    }
    for (let k = 0; k < n; k++) {
        y[2 * k] = re[k] * p.qc[k] - im[k] * p.qs[k];
        y[m - 1 - 2 * k] = -(re[k] * p.qs[k] + im[k] * p.qc[k]);
    }
    const h = m / 2, scale = 1 / (m * 32768);
    for (let i = 0; i < h; i++) {
        out[i] = y[i + h] * scale;
        out[m + h + i] = -y[i] * scale;
    }
    for (let i = 0; i < m; i++) {
        out[h + i] = -y[m - 1 - i] * scale;
    }
};

const parseASC = (b) => {
    const r = new Bits(b);
    let type = r.read(5);
    if (type === 31) {
        type = 32 + r.read(6);
    }
    let index = r.read(4);
    const rate = index === 15 ? r.read(24) : RATES[index];
    if (index === 15) {
        index = RATES.indexOf(rate);
    }
    return { type, index, rate, channels: r.read(4) };
};

class AACDecoder {
    constructor(asc) {
        const c = parseASC(asc);
        if (c.type !== 2 || c.index < 0 || c.channels < 1 || c.channels > 2) {
            throw new Error("aac: unsupported config");
        }
        this.index = c.index;
        this.rate = c.rate;
        this.channels = c.channels;
        this.reset();
    }
    reset() {
        this.state = Array.from({ length: this.channels }, () => ({ overlap: new Float32Array(1024), shape: 0 }));
    }
    info(r, s) {
        r.read(1);
        s.seq = r.read(2);
        s.shape = r.read(1);
        if (s.seq === 2) {
            s.maxSfb = r.read(4);
            const g = r.read(7);
            s.groups = [1];
            for (let i = 6; i >= 0; i--) {
                if ((g >> i) & 1) {
                    s.groups[s.groups.length - 1]++;
                } else {
                    s.groups.push(1);
                }
            }
            s.swb = SWB_SHORT[this.index];
            s.numSwb = NUM_SWB_SHORT[this.index];
        } else {
            s.maxSfb = r.read(6);
            if (r.read(1)) {
                throw new Error("aac: prediction");
            }
            s.groups = [1];
            s.swb = SWB_LONG[this.index];
            s.numSwb = NUM_SWB_LONG[this.index];
        }
        if (s.maxSfb > s.numSwb) {
            throw new Error("aac: bad max_sfb");
        }
    }
    ics(r, shared) {
        const s = { gain: r.read(8) };
        if (shared) {
            Object.assign(s, shared);
        } else {
            this.info(r, s);
        }
        const short = s.seq === 2, bits = short ? 3 : 5, esc = (1 << bits) - 1;
        const cb = s.cb = new Uint8Array(512), sf = s.sf = new Float64Array(512);
        for (let g = 0; g < s.groups.length; g++) {
            let k = 0;
            while (k < s.maxSfb) {
                const c = r.read(4);
                let len = 0, inc;
                do {
                    inc = r.read(bits);
                    len += inc;
                } while (inc === esc);
                if (c === 12 || k + len > s.maxSfb) {
                    throw new Error("aac: bad section");
                }
                cb.fill(c, g * 64 + k, g * 64 + k + len);
                k += len;
            }
        }
        let gain = s.gain, is = 0, noise = s.gain - 90, first = true;
        for (let g = 0; g < s.groups.length; g++) {
            for (let b = 0; b < s.maxSfb; b++) {
                const i = g * 64 + b, c = cb[i];
                if (c === 14 || c === 15) {
                    is += r.huff(SF_TREE) - 60;
                    sf[i] = is;
                } else if (c === 13) {
                    noise += first ? r.read(9) - 256 : r.huff(SF_TREE) - 60;
                    first = false;
                    sf[i] = noise;
                } else if (c) {
                    gain += r.huff(SF_TREE) - 60;
                    sf[i] = gain;
                }
            }
        }
        const pulses = [];
        if (r.read(1)) {
            if (short) {
                throw new Error("aac: pulse in short window");
            }
            const count = r.read(2) + 1;
            let k = s.swb[r.read(6)];
            for (let i = 0; i < count; i++) {
                k += r.read(5);
                pulses.push([k, r.read(4)]);
            }
        }
        s.tns = null;
        if (r.read(1)) {
            s.tns = [];
            for (let w = 0; w < (short ? 8 : 1); w++) {
                const filters = [], count = r.read(short ? 1 : 2);
                if (count) {
                    const res = r.read(1);
                    for (let f = 0; f < count; f++) {
                        const flt = { len: r.read(short ? 4 : 6), order: r.read(short ? 3 : 5), dir: 0, coef: [] };
                        if (flt.order) {
                            flt.dir = r.read(1);
                            const comp = r.read(1), map = TNS_COEF[2 * comp + res];
                            for (let i = 0; i < flt.order; i++) {
                                flt.coef.push(map[r.read(res + 3 - comp)]);
                            }
                        }
                        filters.push(flt);
                    }
                }
                s.tns.push(filters);
            }
        }
        if (r.read(1)) {
            throw new Error("aac: gain control");
        }
        const q = new Int32Array(1024);
        let win = 0;
        for (let g = 0; g < s.groups.length; g++) {
            for (let b = 0; b < s.maxSfb; b++) {
                const c = cb[g * 64 + b];
                if (c === 0 || c > 11) {
                    continue;
                }
                const t = SPEC_TREES[c - 1], mod = MOD[c - 1], off = OFF[c - 1], dim = c < 5 ? 4 : 2;
                for (let w = 0; w < s.groups[g]; w++) {
                    const base = (win + w) * 128;
                    for (let k = s.swb[b]; k < s.swb[b + 1]; k += dim) {
                        let sym = r.huff(t);
                        const at = base + k;
                        for (let j = dim - 1; j >= 0; j--) {
                            q[at + j] = (sym % mod) - off;
                            sym = Math.floor(sym / mod);
                        }
                        if (!off) {
                            for (let j = 0; j < dim; j++) {
                                if (q[at + j] && r.bit()) {
                                    q[at + j] = -q[at + j];
                                }
                            }
                        }
                        if (c === 11) {
                            for (let j = 0; j < dim; j++) {
                                if (Math.abs(q[at + j]) === 16) {
                                    let n = 4;
                                    while (r.bit()) {
                                        if (++n > 13) {
                                            throw new Error("aac: bad escape");
                                        }
                                    }
                                    const v = (1 << n) + r.read(n);
                                    q[at + j] = q[at + j] < 0 ? -v : v;
                                }
                            }
                        }
                    }
                }
            }
            win += s.groups[g];
        }
        for (const [k, amp] of pulses) {
            q[k] += q[k] < 0 ? -amp : amp;
        }
        const x = s.x = new Float64Array(1024);
        win = 0;
        for (let g = 0; g < s.groups.length; g++) {
            for (let b = 0; b < s.maxSfb; b++) {
                const i = g * 64 + b, c = cb[i], lo = s.swb[b], hi = s.swb[b + 1];
                for (let w = 0; w < s.groups[g]; w++) {
                    const base = (win + w) * 128;
                    if (c === 13) {
                        let e = 0;
                        for (let k = lo; k < hi; k++) {
                            const v = Math.random() * 2 - 1;
                            x[base + k] = v;
                            e += v * v;
                        }
                        const scale = Math.pow(2, 0.25 * sf[i]) / Math.sqrt(e || 1);
                        for (let k = lo; k < hi; k++) {
                            x[base + k] *= scale;
                        }
                    } else if (c && c < 12) {
                        const scale = Math.pow(2, 0.25 * (sf[i] - 100));
                        for (let k = lo; k < hi; k++) {
                            const v = q[base + k], a = v < 0 ? -v : v;
                            const m = (a < 8192 ? POW43[a] : Math.pow(a, 4 / 3)) * scale;
                            x[base + k] = v < 0 ? -m : m;
                        }
                    }
                }
            }
            win += s.groups[g];
        }
        return s;
    }
    stereo(r, a, b, msPresent, ms) {
        let win = 0;
        for (let g = 0; g < a.groups.length; g++) {
            for (let sb = 0; sb < a.maxSfb; sb++) {
                const i = g * 64 + sb, lo = a.swb[sb], hi = a.swb[sb + 1], cb = b.cb[i];
                for (let w = 0; w < a.groups[g]; w++) {
                    const base = (win + w) * 128;
                    if (cb === 14 || cb === 15) {
                        const scale = (cb === 15 ? 1 : -1) * (msPresent && ms[i] ? -1 : 1) * Math.pow(2, -0.25 * b.sf[i]);
                        for (let k = lo; k < hi; k++) {
                            b.x[base + k] = a.x[base + k] * scale;
                        }
                    } else if (ms[i] && a.cb[i] < 13 && cb < 13) {
                        for (let k = lo; k < hi; k++) {
                            const l = a.x[base + k], rr = b.x[base + k];
                            a.x[base + k] = l + rr;
                            b.x[base + k] = l - rr;
                        }
                    }
                }
            }
            win += a.groups[g];
        }
    }
    tns(s) {
        if (!s.tns) {
            return;
        }
        const short = s.seq === 2, top = Math.min(short ? TNS_MAX_SHORT[this.index] : TNS_MAX_LONG[this.index], s.maxSfb);
        const lpc = new Float64Array(32);
        s.tns.forEach((filters, w) => {
            let bottom = s.numSwb;
            for (const f of filters) {
                const hi = bottom;
                bottom = Math.max(0, hi - f.len);
                if (!f.order) {
                    continue;
                }
                for (let i = 0; i < f.order; i++) {
                    const r = -f.coef[i];
                    lpc[i] = r;
                    for (let j = 0; j < (i + 1) >> 1; j++) {
                        const a = lpc[j], b = lpc[i - 1 - j];
                        lpc[j] = a + r * b;
                        lpc[i - 1 - j] = b + r * a;
                    }
                }
                let start = s.swb[Math.min(bottom, top)];
                const end = s.swb[Math.min(hi, top)], size = end - start;
                if (size <= 0) {
                    continue;
                }
                let inc = 1;
                if (f.dir) {
                    inc = -1;
                    start = end - 1;
                }
                start += w * 128;
                for (let m = 0; m < size; m++, start += inc) {
                    for (let i = 1; i <= Math.min(m, f.order); i++) {
                        s.x[start] -= s.x[start - i * inc] * lpc[i - 1];
                    }
                }
            }
        });
    }
    synth(s, st, out) {
        const [long, short] = WINDOWS[s.shape], [plong, pshort] = WINDOWS[st.shape], buf = new Float64Array(2048);
        if (s.seq === 2) {
            const y = new Float64Array(256);
            for (let w = 0; w < 8; w++) {
                imdct(s.x, w * 128, 128, y);
                const left = w ? short : pshort, at = 448 + w * 128;
                for (let n = 0; n < 128; n++) {
                    buf[at + n] += y[n] * left[n];
                    buf[at + 128 + n] += y[128 + n] * short[127 - n];
                }
            }
        } else {
            imdct(s.x, 0, 1024, buf);
            for (let n = 0; n < 1024; n++) {
                if (s.seq === 3) {
                    buf[n] *= n < 448 ? 0 : n < 576 ? pshort[n - 448] : 1;
                } else {
                    buf[n] *= plong[n];
                }
                const m = 1024 + n;
                if (s.seq === 1) {
                    buf[m] *= n < 448 ? 1 : n < 576 ? short[127 - (n - 448)] : 0;
                } else {
                    buf[m] *= long[1023 - n];
                }
            }
        }
        for (let n = 0; n < 1024; n++) {
            out[n] = buf[n] + st.overlap[n];
            st.overlap[n] = buf[1024 + n];
        }
        st.shape = s.shape;
    }
    decode(frame) {
        const r = new Bits(frame), chans = [];
        for (;;) {
            const id = r.read(3);
            if (id === 7) {
                break;
            }
            if (id === 0 || id === 3) {
                r.read(4);
                chans.push(this.ics(r, null));
            } else if (id === 1) {
                r.read(4);
                const shared = r.read(1) ? {} : null;
                const ms = new Uint8Array(512);
                let msPresent = 0;
                if (shared) {
                    this.info(r, shared);
                    msPresent = r.read(2);
                    if (msPresent === 1) {
                        for (let g = 0; g < shared.groups.length; g++) {
                            for (let b = 0; b < shared.maxSfb; b++) {
                                ms[g * 64 + b] = r.bit();
                            }
                        }
                    } else if (msPresent === 2) {
                        ms.fill(1);
                    }
                }
                const a = this.ics(r, shared), b = this.ics(r, shared);
                if (shared) {
                    this.stereo(r, a, b, msPresent, ms);
                } else {
                    this.stereo(r, a, b, 0, ms);
                }
                chans.push(a, b);
            } else if (id === 4) {
                r.read(4);
                const align = r.read(1);
                let n = r.read(8);
                if (n === 255) {
                    n += r.read(8);
                }
                if (align) {
                    r.p = (r.p + 7) & ~7;
                }
                r.p += 8 * n;
            } else if (id === 6) {
                let n = r.read(4);
                if (n === 15) {
                    n += r.read(8) - 1;
                }
                r.p += 8 * n;
            } else {
                throw new Error("aac: element " + id);
            }
            if (r.p > frame.length * 8) {
                throw new Error("aac: frame overrun");
            }
        }
        if (chans.length !== this.channels) {
            throw new Error("aac: channel count");
        }
        return chans.map((s, c) => {
            this.tns(s);
            const out = new Float32Array(1024);
            this.synth(s, this.state[c], out);
            return out;
        });
    }
}

const u16 = (b, o) => (b[o] << 8) | b[o + 1];
const u32 = (b, o) => ((b[o] << 24) | (b[o + 1] << 16) | (b[o + 2] << 8) | b[o + 3]) >>> 0;
const tag = (b, o) => String.fromCharCode(b[o], b[o + 1], b[o + 2], b[o + 3]);

const header = (b, o, end) => {
    if (o + 8 > end) {
        return null;
    }
    let size = u32(b, o), hdr = 8;
    if (size === 1) {
        if (o + 16 > end) {
            return null;
        }
        size = u32(b, o + 8) * 4294967296 + u32(b, o + 12);
        hdr = 16;
    } else if (size === 0) {
        size = end - o;
    }
    if (size < hdr) {
        throw new Error("mp4: bad box");
    }
    return { type: tag(b, o + 4), start: o, body: o + hdr, end: o + size };
};

const child = (b, box, type, skip = 0) => {
    for (let o = box.body + skip; o < box.end;) {
        const h = header(b, o, box.end);
        if (!h) {
            break;
        }
        if (h.type === type) {
            return h;
        }
        o = h.end;
    }
    return null;
};

const path = (b, box, ...types) => {
    for (const t of types) {
        box = box && child(b, box, t);
    }
    return box;
};

const descriptor = (b, o) => {
    const t = b[o++];
    let len = 0;
    for (let i = 0; i < 4; i++) {
        const v = b[o++];
        len = len * 128 + (v & 127);
        if (!(v & 128)) {
            break;
        }
    }
    return { tag: t, body: o, end: o + len };
};

const parseInit = (b, moov) => {
    const trak = child(b, moov, "trak"), mdia = path(b, trak, "mdia"), mdhd = path(b, mdia, "mdhd");
    const stsd = path(b, mdia, "minf", "stbl", "stsd");
    if (!mdhd || !stsd) {
        throw new Error("mp4: no audio track");
    }
    const timescale = u32(b, mdhd.body + (b[mdhd.body] === 1 ? 20 : 12));
    const entry = header(b, stsd.body + 8, stsd.end);
    if (!entry || entry.type !== "mp4a") {
        throw new Error("mp4: not mp4a");
    }
    const trex = path(b, moov, "mvex", "trex");
    return {
        timescale,
        asc: audioConfig(b, entry),
        duration: trex ? u32(b, trex.body + 12) : 0,
        size: trex ? u32(b, trex.body + 16) : 0,
    };
};

const audioConfig = (b, entry) => {
    const esds = child(b, entry, "esds", 28);
    if (!esds) {
        throw new Error("mp4: no esds");
    }
    let d = descriptor(b, esds.body + 4);
    if (d.tag !== 3) {
        throw new Error("mp4: bad esds");
    }
    const flags = b[d.body + 2];
    let o = d.body + 3 + (flags & 128 ? 2 : 0) + (flags & 64 ? b[d.body + 3] + 1 : 0) + (flags & 32 ? 2 : 0);
    d = descriptor(b, o);
    if (d.tag !== 4) {
        throw new Error("mp4: bad esds");
    }
    d = descriptor(b, d.body + 13);
    if (d.tag !== 5) {
        throw new Error("mp4: no audio config");
    }
    return b.slice(d.body, d.end);
};

const parseFragment = (b, moof, init) => {
    const traf = child(b, moof, "traf"), tfhd = path(b, traf, "tfhd"), tfdt = path(b, traf, "tfdt");
    if (!tfhd) {
        throw new Error("mp4: no tfhd");
    }
    const tf = u32(b, tfhd.body) & 0xffffff;
    let o = tfhd.body + 8 + (tf & 1 ? 8 : 0) + (tf & 2 ? 4 : 0);
    const duration = tf & 8 ? u32(b, o) : init.duration;
    o += tf & 8 ? 4 : 0;
    const size = tf & 16 ? u32(b, o) : init.size;
    const time = !tfdt ? 0 : b[tfdt.body] === 1 ? u32(b, tfdt.body + 4) * 4294967296 + u32(b, tfdt.body + 8) : u32(b, tfdt.body + 4);
    const samples = [];
    let data = -1;
    for (let p = traf.body; p < traf.end;) {
        const h = header(b, p, traf.end);
        p = h.end;
        if (h.type !== "trun") {
            continue;
        }
        const f = u32(b, h.body) & 0xffffff, count = u32(b, h.body + 4);
        let q = h.body + 8;
        if (f & 1) {
            data = moof.start + (u32(b, q) | 0);
            q += 4;
        } else if (data < 0) {
            data = moof.end + 8;
        }
        q += f & 4 ? 4 : 0;
        for (let i = 0; i < count; i++) {
            const d = f & 0x100 ? u32(b, q) : duration;
            q += f & 0x100 ? 4 : 0;
            const s = f & 0x200 ? u32(b, q) : size;
            q += (f & 0x200 ? 4 : 0) + (f & 0x400 ? 4 : 0) + (f & 0x800 ? 4 : 0);
            samples.push({ start: data, end: data + s, duration: d });
            data += s;
        }
    }
    return { time, samples };
};

const TAPS = 16, PHASES = 256;
const KERNEL = (() => {
    const k = new Float32Array((PHASES + 1) * TAPS);
    for (let p = 0; p <= PHASES; p++) {
        for (let j = 0; j < TAPS; j++) {
            const t = j - TAPS / 2 + 1 - p / PHASES, x = Math.PI * t / (TAPS / 2);
            const w = Math.abs(t) >= TAPS / 2 ? 0 : 0.42 + 0.5 * Math.cos(x) + 0.08 * Math.cos(2 * x);
            k[p * TAPS + j] = (t === 0 ? 1 : Math.sin(Math.PI * t) / (Math.PI * t)) * w;
        }
    }
    return k;
})();

class Resampler {
    constructor(from, channels) {
        this.step = from / 48000;
        this.buf = Array.from({ length: channels }, () => new Float32Array(TAPS / 2));
        this.pos = TAPS / 2;
    }
    push(chans) {
        if (this.step === 1) {
            return chans;
        }
        this.buf = this.buf.map((b, c) => {
            const n = new Float32Array(b.length + chans[c].length);
            n.set(b);
            n.set(chans[c], b.length);
            return n;
        });
        const len = this.buf[0].length, out = this.buf.map(() => []);
        let pos = this.pos;
        while (Math.floor(pos) + TAPS / 2 < len) {
            const i = Math.floor(pos), k = Math.round((pos - i) * PHASES) * TAPS, from = i - TAPS / 2 + 1;
            this.buf.forEach((b, c) => {
                let v = 0;
                for (let j = 0; j < TAPS; j++) {
                    v += b[from + j] * KERNEL[k + j];
                }
                out[c].push(v);
            });
            pos += this.step;
        }
        const drop = Math.max(0, Math.floor(pos) - TAPS / 2 + 1);
        this.buf = this.buf.map((b) => b.slice(drop));
        this.pos = pos - drop;
        return out.map((o) => Float32Array.from(o));
    }
}

const bytes = (...parts) => {
    const list = parts.flat(Infinity).map((p) => typeof p === "string" ? Uint8Array.from(p, (c) => c.charCodeAt(0)) : p);
    const out = new Uint8Array(list.reduce((n, p) => n + p.length, 0));
    let o = 0;
    for (const p of list) {
        out.set(p, o);
        o += p.length;
    }
    return out;
};
const be = (n, v) => Uint8Array.from({ length: n }, (_, i) => Math.floor(v / Math.pow(2, 8 * (n - 1 - i))) % 256);
const box = (type, ...parts) => {
    const body = bytes(...parts);
    return bytes(be(4, body.length + 8), type, body);
};
const full = (type, version, flags, ...parts) => box(type, be(1, version), be(3, flags), ...parts);
const zeros = (n) => new Uint8Array(n);
const MATRIX = [0x10000, 0, 0, 0, 0x10000, 0, 0, 0, 0x40000000].map((v) => be(4, v));

const opusInit = (channels) => bytes(
    box("ftyp", "iso6", be(4, 0), "iso6", "mp41"),
    box("moov",
        full("mvhd", 0, 0, zeros(8), be(4, 1000), zeros(4), be(4, 0x10000), be(2, 0x100), zeros(10), MATRIX, zeros(24), be(4, 2)),
        box("trak",
            full("tkhd", 0, 3, zeros(8), be(4, 1), zeros(16), zeros(4), be(2, 0x100), zeros(2), MATRIX, zeros(8)),
            box("mdia",
                full("mdhd", 0, 0, zeros(8), be(4, 48000), zeros(4), be(2, 0x55c4), zeros(2)),
                full("hdlr", 0, 0, zeros(4), "soun", zeros(12), "m82", zeros(1)),
                box("minf",
                    full("smhd", 0, 0, zeros(4)),
                    box("dinf", full("dref", 0, 0, be(4, 1), full("url ", 0, 1))),
                    box("stbl",
                        full("stsd", 0, 0, be(4, 1), box("Opus", zeros(6), be(2, 1), zeros(8), be(2, channels), be(2, 16), zeros(4), be(4, 48000 * 65536),
                            box("dOps", be(1, 0), be(1, channels), be(2, 312), be(4, 48000), be(2, 0), be(1, 0)))),
                        full("stts", 0, 0, zeros(4)),
                        full("stsc", 0, 0, zeros(4)),
                        full("stsz", 0, 0, zeros(8)),
                        full("stco", 0, 0, zeros(4)))))),
        box("mvex", full("trex", 0, 0, be(4, 1), be(4, 1), zeros(12)))));

const opusFragment = (seq, time, packets) => {
    if (!packets.length) {
        return new Uint8Array(0);
    }
    const trun = full("trun", 0, 0x301, be(4, packets.length), zeros(4), packets.map((p) => [be(4, 960), be(4, p.length)]));
    const moof = box("moof", full("mfhd", 0, 0, be(4, seq)), box("traf", full("tfhd", 0, 0x20000, be(4, 1)), full("tfdt", 1, 0, be(8, time)), trun));
    moof.set(be(4, moof.length + 8), moof.length - trun.length + 16);
    return bytes(moof, box("mdat", packets));
};

const pause = () => globalThis.scheduler && scheduler.yield ? scheduler.yield() : new Promise((r) => setTimeout(r));

class Transcoder {
    constructor() {
        this.buf = new Uint8Array(0);
        this.frag = null;
        this.skip = 0;
        this.chain = Promise.resolve();
        this.init = null;
        this.seq = 0;
        this.busy = false;
        this.gen = 0;
        this.restart();
    }
    restart() {
        this.next = -1;
        if (this.encoder && this.encoder.state !== "closed") {
            this.encoder.close();
        }
        this.encoder = null;
    }
    reset() {
        this.chain = this.chain.then(() => this.clear());
    }
    clear() {
        this.buf = new Uint8Array(0);
        this.frag = null;
        this.skip = 0;
        this.restart();
    }
    push(data) {
        const run = this.chain.then(() => this.process(data));
        this.chain = run.catch(() => this.clear());
        return run;
    }
    start(time) {
        this.restart();
        this.decoder.reset();
        this.resampler = new Resampler(this.decoder.rate, this.decoder.channels);
        this.pcm = [];
        this.queued = 0;
        this.time = Math.round(time * 48000 / this.init.timescale);
        this.packets = [];
        this.encoder = new AudioEncoder({
            output: (chunk) => {
                const p = new Uint8Array(chunk.byteLength);
                chunk.copyTo(p);
                this.packets.push(p);
            },
            error: (e) => {
                this.failed = e;
            },
        });
        this.encoder.configure({ codec: "opus", sampleRate: 48000, numberOfChannels: this.decoder.channels, bitrate: 160000, opus: { frameDuration: 20000 } });
        this.stamp = 0;
    }
    async process(data) {
        let b = this.buf.length ? bytes(this.buf, data) : data, o = 0;
        if (this.skip) {
            const n = Math.min(this.skip, b.length);
            b = b.subarray(n);
            this.skip -= n;
        }
        const out = [];
        for (;;) {
            const f = this.frag;
            if (f) {
                const ready = [];
                while (f.i < f.samples.length && f.samples[f.i].end <= b.length) {
                    ready.push(f.samples[f.i++]);
                }
                if (ready.length) {
                    out.push(await this.fragment(f.time, ready.map((x) => ({ data: b.subarray(x.start, x.end), duration: x.duration }))));
                    f.time = this.next;
                }
                if (f.i < f.samples.length) {
                    o = f.samples[f.i].start;
                    break;
                }
                this.frag = null;
                if (f.end > b.length) {
                    this.skip = f.end - b.length;
                    o = b.length;
                    break;
                }
                o = f.end;
                continue;
            }
            const h = header(b, o, b.length);
            if (!h || h.end > b.length && h.type !== "mdat") {
                break;
            }
            if (h.type === "moov") {
                this.init = parseInit(b, h);
                const dec = new AACDecoder(this.init.asc);
                if (!this.decoder || dec.rate !== this.decoder.rate || dec.channels !== this.decoder.channels) {
                    this.next = -1;
                }
                this.decoder = dec;
                out.push(opusInit(dec.channels));
            } else if (h.type === "moof") {
                const m = header(b, h.end, b.length);
                if (!m) {
                    break;
                }
                if (!this.init) {
                    throw new Error("mp4: fragment before init");
                }
                this.frag = { ...parseFragment(b, h, this.init), i: 0, end: m.end };
                o = m.body;
                continue;
            } else if (h.end > b.length) {
                this.skip = h.end - b.length;
                o = b.length;
                break;
            }
            o = h.end;
        }
        if (this.frag) {
            for (const x of this.frag.samples) {
                x.start -= o;
                x.end -= o;
            }
            this.frag.end -= o;
        }
        this.buf = b.slice(o);
        return bytes(...out);
    }
    async fragment(time, samples) {
        if (time !== this.next || !this.encoder) {
            this.start(time);
        }
        const ch = this.decoder.channels;
        let i = 0;
        for (const s of samples) {
            const pcm = this.resampler.push(this.decoder.decode(s.data));
            this.pcm.push(pcm);
            this.queued += pcm[0].length;
            this.next = time += s.duration;
            if (++i % 64 === 0) {
                await pause();
            }
        }
        const n = this.queued - this.queued % 960;
        if (n) {
            const data = new Float32Array(n * ch), rest = Array.from({ length: ch }, () => []);
            let at = 0;
            for (const pcm of this.pcm) {
                const take = Math.max(0, Math.min(pcm[0].length, n - at));
                for (let c = 0; c < ch; c++) {
                    data.set(pcm[c].subarray(0, take), c * n + at);
                    if (take < pcm[c].length) {
                        rest[c].push(pcm[c].subarray(take));
                    }
                }
                at += take;
            }
            this.pcm = rest[0].length ? [rest.map((r) => Float32Array.from(r.flatMap((x) => Array.from(x))))] : [];
            this.queued -= n;
            this.encoder.encode(new AudioData({ format: "f32-planar", sampleRate: 48000, numberOfFrames: n, numberOfChannels: ch, timestamp: this.stamp, data }));
            this.stamp += n * 1e6 / 48000;
            await this.encoder.flush();
        }
        if (this.failed) {
            throw this.failed;
        }
        const packets = this.packets, at = this.time;
        this.packets = [];
        this.time += packets.length * 960;
        return opusFragment(++this.seq, at, packets);
    }
}
