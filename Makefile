# Compiler to use
CXX = g++

# Compiler flags
# -I defines include paths, -D defines macros
CXXFLAGS = -std=c++11 -I/usr/include/SDL2 -D_REENTRANT

# Library flags
# -l specifies the libraries to link against
LDLIBS = -lggml -lwhisper -lSDL2

# If you need to specify library paths (like in your previous attempt), 
# uncomment the line below and add your paths:
# LDFLAGS = -L/path/to/whisper/libs -L.

# The name of the final executable
TARGET = stream

# The source files
SRCS = stream.cpp common-sdl.cpp common.cpp

# Define object files based on source files (swapping .cpp for .o)
OBJS = $(SRCS:.cpp=.o)

# The default target to build
all: $(TARGET)

# Rule to link the program
$(TARGET): $(OBJS)
	$(CXX) $(LDFLAGS) -o $@ $^ $(LDLIBS)

# Rule to compile source files into object files
%.o: %.cpp
	$(CXX) $(CXXFLAGS) -c $< -o $@

# Rule to clean up build artifacts
clean:
	rm -f $(TARGET) $(OBJS)